package domain

//stores a character class's name and its' skill-choice rules
//private values
type Class struct {
	//class name
	name string
	//the skills available to choose from
	skillOptions []string
	//how many skills can be chosen
	skillChoiceCount int
}

func NewClass(name string, skillOptions []string, skillChoiceCount int) *Class {
	//creates a Class with those values and returns its address.
	return &Class{name: name, skillOptions: skillOptions, skillChoiceCount: skillChoiceCount}
}

//returns the name of the class (ex. barbarian)
func (class *Class) Name() string { return class.name }

//SkillOptions returns the skills options as a new slice
// ... expands the slice into induvidual arguments to append
//append adds those elements to a new empty slice, creating a copy (the returned slice won't change the class's stored options)
func (class *Class) SkillOptions() []string { return append([]string(nil), class.skillOptions...)}

//SkillChoiceCount returns the number of skills a character may choose from this class’s options.
func (class *Class) SkillChoiceCount() int { return class.skillChoiceCount }

// ClassRepository provides lookup access to class data.
type ClassRepository interface {
	//requires the provider to look up a class by name and return either a *Class or an error
	GetByName(name string) (*Class, error)
}

//RaceAbilityBonus is one ability-score increase granted by a race.
//public values
type RaceAbilityBonus struct {
	//which ability score is affected (ex.strength)
	Ability string
	//by how many points
	Points int
}

//RaceAbilityRepository declares the interface for a provider of racial ability bonuses.
type RaceAbilityRepository interface {
	//Requires the provider to look up a race and return its ability bonuses as a slice, or return an error if it cannot complete the lookup.
	GetByRace(race string) ([]RaceAbilityBonus, error)
}