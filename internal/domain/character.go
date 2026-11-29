package domain

import (
	//creates errir values with errors.New, such as validation failures
	"errors"
	//creates errors that include values, using fmt.Errorf (f.ex) an invalid ability name
	"fmt"
	//works with slices: sorts and compares ability scores, copies slices, and checks whether a value is present
	"slices"
	//trims whitespasce and converts spell names to lowercase
	"strings"
)

// const() is a syntax for grouping constant declarations
// each name is constant aka its value is fixed and cannot be reassigned
// values declared at the package level, not just for this file (other files in the same domain package can use them)
// because the values start with uppercase letters the values are public so other packages can use them too through (domain.MaxLevel)
const (
	//MainHandSlot identifies the character's primary weapon slot
	MainHandSlot = "main hand"
	//OffHandSlot identifies the character's secondary weapon slot
	OffHandSlot = "off hand"
	//MaxLevel is the highest possible level a character can reach (according to the SDR)
	MaxLevel = 20
	//MaxAbilityScore is the highest possible ability score a character can reach
	//abilities are the stuff like strength, dexterity etc.
	//for most cases the MaxAbilityScore is 20 but there are special cases that allow it to be 30 (such as through certain magic items)
	MaxAbilityScore = 30
)

// var() declares variables that unlike const() can be changed
// declared values of errors that callers (methods or functions) check with errors.Is (ex. errors.Is(err, domain.ErrNotAWeapon))
var (
	ErrNotFound   = errors.New("not found")
	ErrNotAWeapon = errors.New("equipment is not a weapon")
	ErrNotArmor   = errors.New("equipment is not armor")
	ErrNotAShield = errors.New("equipment is not a shield")
)

// AbilityScores holds the six ability scores
// value object- object identified by its contents, not by unique identity
// basically you can have the same 2 ability scores for 2 different characters and no one cares
type AbilityScores struct {
	//Strength, Dexterity, Constitution, Intelligence, Wisdom, Charisma
	Str, Dex, Con, Int, Wis, Cha int
}

// HasStandardArray reports whether the scores use 15, 14, 13, 12, 10 and 8 each (the order does not matter)
// true if every value appears once, false otherwise
func (scores AbilityScores) HasStandardArray() bool {
	//In Go, := is for declaration + assignment, whereas = is for assignment only (f.ex var foo int = 10 is the same as foo := 10.)
	//collects the ability scores into a new slice (array that can grow)
	values := []int{scores.Str, scores.Dex, scores.Con, scores.Int, scores.Wis, scores.Cha}
	//sorts the values to make the checking of them easier
	slices.Sort(values)
	//returns true or false depending on if the values match the standard ones
	return slices.Equal(values, []int{8, 10, 12, 13, 14, 15})
}

// valid checks that all ability scores are between 0 and MaxAbilityScore (30)
// false if score is out of range, otherwise true
// lowercase means that it is private (can only be called from within domain package)
func (scores AbilityScores) valid() bool {
	// _ ignores the index (instead of giving both position and value it only will give the value)
	//names := []string{"Ana", "Ben"}
	// for _, name := range names {
	//     fmt.Println(name)
	// }
	// The _ ignores the index (0, then 1); name gets "Ana", then "Ben".
	//value is the current score
	for _, value := range []int{scores.Str, scores.Dex, scores.Con, scores.Int, scores.Wis, scores.Cha} {
		//checks if the score being currently checked is out of range (if so, returns false)
		if value < 0 || value > MaxAbilityScore {
			return false
		}
	}
	//if all values passed the check it means they are within range (return true)
	return true
}

// character structure stuff
// represents actual domain object and protects it's internal state through encapsulation
type Character struct {
	//identifier
	name string
	//ex. dward, elf
	//affects ability scores
	race string
	//ex. barbarian, warlock
	//affects skill choices and spellcasting
	class string
	level int
	//ex. acolyte, soldier
	//affects skills (ex. AddBackgroundSkills() grants Insights and Religion proficiency for an Acolyte)
	background         string
	scores             AbilityScores
	skillProficiencies []string
	mainHand           string
	offHand            string
	armor              string
	shield             string
	knownSpells        []string
	//a spell prepared to be used
	preparedSpells []string
}

// Plain copy of character's state
// acts as a Data Transfer Object (DTO) or snapshot that makes persistense and data transfer easier
// it provides a copyable, exported-field snapshot of Character; it doesn’t contain the character’s behavior or enforce its rules
// The JSON repository has its own characterRecord DTO for the file format
type CharacterData struct {
	Name                         string
	Race                         string
	Class                        string
	Level                        int
	Background                   string
	Str, Dex, Con, Int, Wis, Cha int //ability scores
	SkillProficiencies           []string
	MainHand                     string
	OffHand                      string
	Armor                        string
	Shield                       string
	KnownSpells                  []string
	PreparedSpells               []string
}

// Simple functions that return specific details of Character or a copy of those details
// ex. Name returns the character's unique name.
func (character *Character) Name() string          { return character.name }
func (character *Character) Race() string          { return character.race }
func (character *Character) Class() string         { return character.class }
func (character *Character) Level() int            { return character.level }
func (character *Character) Background() string    { return character.background }
func (character *Character) Scores() AbilityScores { return character.scores }
func (character *Character) SkillProficiencies() []string {
	return slices.Clone(character.skillProficiencies)
}

// MainHand returns the weapon in the main hand, or "".
func (character *Character) MainHand() string { return character.mainHand }

// OffHand returns the weapon in the off hand, or "".
func (character *Character) OffHand() string { return character.offHand }

// Armor returns the worn armor, or "".
func (character *Character) Armor() string { return character.armor }

// Shield returns the carried shield, or "".
func (character *Character) Shield() string        { return character.shield }
func (character *Character) KnownSpells() []string { return slices.Clone(character.knownSpells) }

// PreparedSpells returns a copy of the prepared spells.
func (character *Character) PreparedSpells() []string { return slices.Clone(character.preparedSpells) }

// NewCharacter creates a level 1-20 character with valid stuff like ability scores etc.
func NewCharacter(name, race, class, background string, level int, scores AbilityScores) (*Character, error) {
	//error prevention section
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("name is required")
	}
	if strings.TrimSpace(race) == "" || strings.TrimSpace(class) == "" {
		return nil, errors.New("race and class are required")
	}
	if level < 1 || level > MaxLevel {
		return nil, errors.New("level must be between 1 and 20")
	}
	if !scores.valid() {
		return nil, errors.New("ability scores must be between 0 and 30")
	}
	// & means address of, so basically the & makes the return type match the pointer
	return &Character{name: name, race: race, class: class, background: background, level: level, scores: scores}, nil
}

// RestoreCharacter is used when the JSON repository loads a saved character; kind of a reconstruction step
// The repository converts the stored record into CharacterData, then calls RestoreCharacter to rebuild the domain Character in json_character_repository.go
// JSON → characterRecord → CharacterData → Character
// returns a Character value
func RestoreCharacter(data CharacterData) *Character {
	//& means the function returns a pointer to this new character
	return &Character{
		//copies the name, race, class, level, and background from the DTO into the corresponding private fields.
		name: data.Name, race: data.Race, class: data.Class, level: data.Level, background: data.Background,
		//creates an AbilityScores value from the six individual scores in data. They’re supplied in the struct’s field order: Strength, Dexterity, Constitution, Intelligence, Wisdom, Charisma.
		scores: AbilityScores{data.Str, data.Dex, data.Con, data.Int, data.Wis, data.Cha},
		//copies the skill-proficiency slice so the new character has its own slice rather than sharing the DTO’s underlying data.
		skillProficiencies: slices.Clone(data.SkillProficiencies),
		//copies the equipment details into the character’s corresponding fields.
		mainHand: data.MainHand, offHand: data.OffHand, armor: data.Armor, shield: data.Shield,
		//copies the known-spell and prepared-spell slices for the same reason as the skill-proficiency slice.
		knownSpells:    slices.Clone(data.KnownSpells),
		preparedSpells: slices.Clone(data.PreparedSpells),
	}
}

// Data() creates a snapshot of Character as a CharacterData value
// this gives other parts of the program to read the Character's state (because it has private values it is not accessible otherwise) (f.ex. JSON repository can save it)
// basically its a reverse of RestoreCharacter
// Data() converts a Character to data; RestoreCharacter() rebuilds one from data
// returns a CharacterData value
func (character *Character) Data() CharacterData {
	//copies the character’s AbilityScores into a local variable, so the code can refer to the scores more conveniently below.
	scores := character.scores
	//creates and returns a CharacterData struct
	return CharacterData{
		//copies those basic fields from the character into the returned data.
		Name: character.name, Race: character.race, Class: character.class, Level: character.level,
		Background: character.background,
		//copies the skill-proficiency slice, so the returned data can’t modify the character’s original slice.
		SkillProficiencies: slices.Clone(character.skillProficiencies),
		//copies the character’s equipment details.
		MainHand: character.mainHand, OffHand: character.offHand, Armor: character.armor, Shield: character.shield,
		//copies the spell slices for the same reason as the skill-proficiency slice.
		KnownSpells:    slices.Clone(character.knownSpells),
		PreparedSpells: slices.Clone(character.preparedSpells),
		//copies each ability score into its own field in CharacterData.
		Str: scores.Str, Dex: scores.Dex, Con: scores.Con, Int: scores.Int, Wis: scores.Wis, Cha: scores.Cha,
	}
}

// ApplyAbilityBonus applies a racial ability-score increase to the character
// returns error if the ability name is unknown or resulting score is > 30
// pointer for character to ensure the update is on the original character
func (character *Character) ApplyAbilityBonus(ability string, points int) error {
	// *int ensures that the score itself is changed not only a held value
	var score *int
	//converts input to lowercase and trimms surrounding spaces, then checks which ability it names
	switch Normalize(ability) {
	//points to the specific ability's for that character field
	case "strength":
		score = &character.scores.Str
	case "dexterity":
		score = &character.scores.Dex
	case "constitution":
		score = &character.scores.Con
	case "intelligence":
		score = &character.scores.Int
	case "wisdom":
		score = &character.scores.Wis
	case "charisma":
		score = &character.scores.Cha
	// if the name doesn't match any ability it returns an error
	// %q includes the input in quotes in the error message
	default:
		return fmt.Errorf("unknown ability %q", ability)
	}
	//error if the abilities summed up exceed the MaxAbilityScore or is below 0
	if *score+points > MaxAbilityScore || *score+points < 0 {
		return errors.New("ability scores must be between 0 and 30")
	}
	//if no errors, updates the score with the added points for the character (changes the character itself)
	*score += points
	//returns nil to indicate success
	return nil
}

// AddSkillProficiencies adds up limit non-empty skills to the character's skill proficiencies
// limit is a maximum number to add
func (character *Character) AddSkillProficiencies(skills []string, limit int) {
	//initilizes a counter for how many skills have actually been added
	added := 0
	//loops over skills in order ignoring the index (_)
	for _, skill := range skills {
		//stops when limit is reached
		if added >= limit {
			break
		}
		//normalizes (lowercase + trimms spaces) current skill then checks that the result isn't empty
		if normalized := Normalize(skill); normalized != "" {
			//appends normalized skill to character's existing proficiencies
			character.skillProficiencies = append(character.skillProficiencies, normalized)
			//updates counter
			added++
		}
	}
}

// AddBackgroundSkills adds the skills granted by the character's background.
// limit == 2 because of project instructions
func (character *Character) AddBackgroundSkills() {
	character.AddSkillProficiencies(backgroundSkills(character.background), 2)
}

// ChangeLevel sets a new level. Levels only go up (the SRD has no level loss), which guarantees that spells already chosen stay castable.
func (character *Character) ChangeLevel(level int) error {
	//ensures the level is between 1 and MaxLevel
	if level < 1 || level > MaxLevel {
		return errors.New("level must be between 1 and 20")
	}
	//ensures the level doesn't decrease
	if level < character.level {
		return errors.New("level cannot decrease")
	}
	//updating level for character
	character.level = level
	return nil
}
