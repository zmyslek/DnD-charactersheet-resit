package domain

type CharacterRepository interface {
	//use of pointer for Character
	//returning a value copy could mean changes apply only to that copy
	
	// GetAll returns every character stored by the repository
	GetAll() ([]*Character, error)
	// GetByName finds one character using it's name (unique)
	GetByName(name string) (*Character, error)
	// Create adds a new character 
	// in case of existing character with the same name it replaces that stored character with the new one
	Create(character *Character) error
	//Update replaces stored data for an existing character
	Update(character *Character) error
	//Delete removes a character found by their name
	Delete(name string) error
}