package domain

//SpellRepository provides lookup access to spell data
type SpellRepository interface {
	//GetByName returns the spell matching requested value
	GetByName(name string) (*Spell, error)
}