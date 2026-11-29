package domain

import (
	"errors"
	"fmt"
)

// EquipWeapon stores a weapon in an empty main-hand or off-hand slot.
func (character *Character) EquipWeapon(weapon *Equipment, slot string) error {
	if !weapon.IsWeapon() {
		return ErrNotAWeapon
	}
	switch Normalize(slot) {
	case MainHandSlot:
		if character.mainHand != "" {
			return errors.New("main hand already occupied")
		}
		character.mainHand = weapon.Name()
	case OffHandSlot:
		if character.offHand != "" {
			return errors.New("off hand already occupied")
		}
		character.offHand = weapon.Name()
	default:
		return fmt.Errorf("slot must be %q or %q", MainHandSlot, OffHandSlot)
	}
	return nil
}

// EquipArmor puts on armor, replacing any armor already worn.
func (character *Character) EquipArmor(armor *Equipment) error {
	if !armor.IsArmor() {
		return ErrNotArmor
	}
	character.armor = armor.Name()
	return nil
}

// EquipShield takes up a shield, replacing any shield already carried.
func (character *Character) EquipShield(shield *Equipment) error {
	if !shield.IsShield() {
		return ErrNotAShield
	}
	character.shield = shield.Name()
	return nil
}

// Unequip empties one slot: "main hand", "off hand", "armor" or "shield".
func (character *Character) Unequip(slot string) error {
	switch Normalize(slot) {
	case MainHandSlot:
		character.mainHand = ""
	case OffHandSlot:
		character.offHand = ""
	case "armor":
		character.armor = ""
	case "shield":
		character.shield = ""
	default:
		return fmt.Errorf("slot must be %q, %q, \"armor\" or \"shield\"", MainHandSlot, OffHandSlot)
	}
	return nil
}

// RemoveEquipment empties every equipment slot.
// basically Unequip on steroids
func (character *Character) RemoveEquipment() {
	character.mainHand, character.offHand, character.armor, character.shield = "", "", "", ""
}

// ProficiencyBonus is derived from the level.
// basically how well they can use the weapon
func (character *Character) ProficiencyBonus() int {
	return ProficiencyBonus(character.level)
}

// ArmorClass calculates armor class from armor, Dexterity, class features and a shield.
func (character *Character) ArmorClass() int {
	scores := character.scores
	return armorClass(character.class, character.armor, character.shield != "", scores.Dex, scores.Con, scores.Wis)
}
