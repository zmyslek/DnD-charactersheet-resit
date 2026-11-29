package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"mpp-zmyslek/internal/domain"
)

type JSONCharacterRepository struct {
	filePath string
	//mutex (mutual exclusion lock) makes sure only one goroutine at a time accesses shared data or a resource
	//helps prevent simultaneous operations from interfering with each other
	mu sync.Mutex
}

// NewJSONCharacterRepository creates a repository that uses filePath for storage.
func NewJSONCharacterRepository(filePath string) *JSONCharacterRepository {
	return &JSONCharacterRepository{filePath: filePath}
}

// characterRecord is the JSON shape of one character in the file
// It is kept separate from the domain type so file details stay in this package.
type characterRecord struct {
	Name               string
	Race               legacyName
	Class              legacyName
	Level              int
	Background         string   `json:",omitempty"`
	SkillProficiencies []string `json:",omitempty"`
	MainHand           string   `json:",omitempty"`
	OffHand            string   `json:",omitempty"`
	Armor              string   `json:",omitempty"`
	Shield             string   `json:",omitempty"`
	KnownSpells        []string `json:",omitempty"`
	PreparedSpells     []string `json:",omitempty"`
	Str                int
	Dex                int
	Con                int
	Int                int
	Wis                int
	Cha                int
}

// custom string stype used for the Race and Class fields
//Its UnmarshalJSON method lets the program read both the newer and older format 
// f.ex (new: "Elf", old: {"Name":"Elf"} are both readable)
type legacyName string

//Unmarshal means decoding JSON data into Go values
//this function is basically using the json.Unmarshal with added error prevention padding
func (name *legacyName) UnmarshalJSON(data []byte) error {
	var text string
	//json.Unmarshal takes Json bytes and fills in a Go variable
	if err := json.Unmarshal(data, &text); err == nil {
		*name = legacyName(text)
		return nil
	}
	var legacy struct{Name,	RaceName, ClassName string}
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	for _, value := range []string{legacy.RaceName, legacy.ClassName, legacy.Name} {
		if value != "" {
			*name = legacyName(value)
			return nil
		}
	}
	*name = ""
	return nil
}

func toRecord(character *domain.Character) characterRecord {
	data := character.Data()
	return characterRecord{
		Name: data.Name, Race: legacyName(data.Race), Class: legacyName(data.Class), Level: data.Level,
		Background: data.Background, SkillProficiencies: data.SkillProficiencies,
		MainHand: data.MainHand, OffHand: data.OffHand, Armor: data.Armor, Shield: data.Shield,
		KnownSpells: data.KnownSpells, PreparedSpells: data.PreparedSpells,
		Str: data.Str, Dex: data.Dex, Con: data.Con, Int: data.Int, Wis: data.Wis, Cha: data.Cha,
	}
}

//DTO (look at domain/character.go for more info)
func (record characterRecord) toCharacter() *domain.Character {
	return domain.RestoreCharacter(domain.CharacterData{
		Name: record.Name, Race: string(record.Race), Class: string(record.Class), Level: record.Level,
		Background: record.Background, SkillProficiencies: record.SkillProficiencies,
		MainHand: record.MainHand, OffHand: record.OffHand, Armor: record.Armor, Shield: record.Shield,
		KnownSpells: record.KnownSpells, PreparedSpells: record.PreparedSpells,
		Str: record.Str, Dex: record.Dex, Con: record.Con, Int: record.Int, Wis: record.Wis, Cha: record.Cha,
	})
}


// GetAll reads and decodes the complete character collection from the JSON file.
func (r *JSONCharacterRepository) GetAll() ([]*domain.Character, error) {
	//called before a protected operation
	r.mu.Lock()
	//when operation is done
	defer r.mu.Unlock()
	return r.readAll()
}

// GetByName returns the character with exactly this name.
func (r *JSONCharacterRepository) GetByName(name string) (*domain.Character, error) {
	characters, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	for _, character := range characters {
		if character.Name() == name {
			return character, nil
		}
	}
	// Prints as: character "Name" not found
	return nil, fmt.Errorf("character %q %w", name, domain.ErrNotFound)
}

// Create inserts a new character or replaces the record with the same name.
func (r *JSONCharacterRepository) Create(character *domain.Character) error {
	return r.change(func(characters []*domain.Character) ([]*domain.Character, error) {
		//creating an existing name updates that record instead of leaving duplicate records that could make lookup ambiguous
		for index, existing := range characters {
			if existing.Name() == character.Name() {
				characters[index] = character
				return characters, nil
			}
		}
		return append(characters, character), nil
	})
}

// Update replaces an existing record and returns an error if its name is unknown.
func (r *JSONCharacterRepository) Update(character *domain.Character) error {
	return r.change(func(characters []*domain.Character) ([]*domain.Character, error) {
		for index, existing := range characters {
			if existing.Name() == character.Name() {
				characters[index] = character
				return characters, nil
			}
		}
		return nil, fmt.Errorf("character %w", domain.ErrNotFound)
	})
}

// Delete removes the named record.
func (r *JSONCharacterRepository) Delete(name string) error {
	return r.change(func(characters []*domain.Character) ([]*domain.Character, error) {
		for index, character := range characters {
			if character.Name() == name {
				return append(characters[:index], characters[index+1:]...), nil
			}
		}
		return nil, fmt.Errorf("character %w", domain.ErrNotFound)
	})
}

//safety feature 
//goal is to safely handle operations that read the saved characters, modify them, then save them back
//f.ex. adding or removing a character
func (r *JSONCharacterRepository) change(modify func([]*domain.Character) ([]*domain.Character, error)) error {
	//ensures no other gorutne can run a competing change at the same time
	r.mu.Lock()
	//will unlock mutex when done
	defer r.mu.Unlock()
	//reads current characters
	characters, err := r.readAll()
	if err != nil {
		return err
	}
	//calls modify (parameter) to profuce an updated list
	characters, err = modify(characters)
	if err != nil {
		return err
	}
	//writes an updated list
	return r.writeAll(characters)
}

func (r *JSONCharacterRepository) readAll() ([]*domain.Character, error) {
	file, err := os.Open(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.Character{}, nil
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var records []characterRecord
	if err := json.NewDecoder(file).Decode(&records); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}
	characters := make([]*domain.Character, 0, len(records))
	for _, record := range records {
		characters = append(characters, record.toCharacter())
	}
	return characters, nil
}

// writeAll writes to a temporary file and renames it over the real file
// ensures that the file is always either the old or the new version, never half-written.
func (r *JSONCharacterRepository) writeAll(characters []*domain.Character) error {
	//creates an empty slice for the JSON-friendly characterRecord values, with room for all characters
	records := make([]characterRecord, 0, len(characters))
	for _, character := range characters {
		//converts each domain character to a characterRecord and adds it to the slice
		records = append(records, toRecord(character))
	}
	//oposite of json.Unmarshal
	//turns go to json basically
	//"  " means indent each level by two spaces
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}
	//creates a uniquely named temporary file in the same directory as the destination file 
	//returned temp is the open file
	temp, err := os.CreateTemp(filepath.Dir(r.filePath), ".characters-*.json")
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	//Schedules cleanup of the temporary file when the function exits. 
	//After a successful rename, the old temporary path no longer exists, so there’s nothing left to remove.
	defer os.Remove(temp.Name()) 
	if _, err := temp.Write(data); err != nil {
		//attempts to close the file before returning the write error
		temp.Close()
		return fmt.Errorf("failed to write file: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	// CreateTemp makes owner-only files; keep the file readable like before.
	//os.Chmod changes a file's permission without changing its contents
	//here it sets the temporary JSON file’s permissions before it replaces the saved file. 
	// On Unix-style systems, 0o644 means the owner can read and write the file, while everyone else can read it. 
	// This counteracts os.CreateTemp, which creates files with more restrictive permissions by default. 
	// On Windows, permission behavior is less directly represented by these Unix-style bits.
	if err := os.Chmod(temp.Name(), 0o644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return os.Rename(temp.Name(), r.filePath)
}
