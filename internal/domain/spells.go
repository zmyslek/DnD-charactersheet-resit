package domain

//used below to check whether a class name is in a slice.
import "slices"

// Spell is a spell from the SRD spell list.
//private values
type Spell struct {
	//spell name
	name    string
	//spell level (0 represents a cantrip)
	level   int
	//stores the class names whose spell lists include this spell
	classes []string
}

//NewSpell creates a spell
func NewSpell(name string, level int, classes []string) *Spell {
	//Creates an empty string slice with capacity for all supplied class names
	//Setting capacity up front can avoid extra allocations as names are appended
	normalized := make([]string, 0, len(classes))
	//iterates through supplied class names ignoring the index
	for _, class := range classes {
		//adds eacg class name after normalizing (lowercase + trimming spaces) it
		normalized = append(normalized, Normalize(class))
	}
	//creates and returns a spell
	return &Spell{name: name, level: level, classes: normalized}
}

// Name returns the spell name.
func (spell *Spell) Name() string {return spell.name}

// Level returns 0 for a cantrip and 1-9 for other spells.
func (spell *Spell) Level() int { return spell.level }

// AvailableTo reports whether the spell is on the class's spell list.
func (spell *Spell) AvailableTo(class string) bool {
	//normalizes the names provided by the caller and then checks whether the normalized name is in the stored class list
	return slices.Contains(spell.classes, Normalize(class))
}