package domain

import "strings"

//an item from the SDR equipment list
type Equipment struct {
	name string
	equipmentType string
}

// NewEquipment creates an item with its CSV type ("Weapon", "Armor", ...).
func NewEquipment(name, equipmentType string) *Equipment {
	//returns the new equipment making sure its pointing back correctly with &
	return &Equipment{name: name, equipmentType: equipmentType}
}

//Name returns item name
func (equipment *Equipment) Name() string { return equipment.name }

//Type returns the item type from the data file
func (equipment *Equipment) Type() string { return equipment.equipmentType }

//IsWeapon reports whether the item can be held as a weapon
func (equipment *Equipment) IsWeapon() bool {
	//EqualFold ensures that capitalization is not considered
	return strings.EqualFold(equipment.equipmentType, "Weapon")
}

//IsShield checks if the item is a shield
func (equipment *Equipment) IsShield() bool {
	return strings.EqualFold(equipment.name, "Shield")
}

//IsArmor checks if the item is in the armor category
//shields are their own category even though they are listed as armor in the data file
func (equipment *Equipment) IsArmor() bool {
	return strings.EqualFold(equipment.equipmentType, "Armor") && !equipment.IsShield()
}