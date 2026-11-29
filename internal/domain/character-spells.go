package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// RemoveSpells empties the known and prepared spell lists.
func (character *Character) RemoveSpells() {
	character.knownSpells, character.preparedSpells = nil, nil
}

// CanAddSpell reports whether this class may learn (prepare=false) or prepare
// (prepare=true) spells at its current level.
func (character *Character) CanAddSpell(prepare bool) error {
	if !character.CanCastSpells() {
		return errors.New("this class can't cast spells")
	}
	if prepare && !character.IsPreparedCaster() {
		return errors.New("this class learns spells and can't prepare them")
	}
	if !prepare && character.IsPreparedCaster() {
		return errors.New("this class prepares spells and can't learn them")
	}
	return nil
}

// LearnSpell adds a spell to the known spells.
func (character *Character) LearnSpell(spell *Spell) error {
	return character.addSpell(spell, false)
}

// PrepareSpell adds a spell to the prepared spells.
func (character *Character) PrepareSpell(spell *Spell) error {
	return character.addSpell(spell, true)
}

func (character *Character) addSpell(spell *Spell, prepare bool) error {
	if err := character.CanAddSpell(prepare); err != nil {
		return err
	}
	name := strings.ToLower(spell.Name())
	if !spell.AvailableTo(character.class) {
		return fmt.Errorf("spell %s is not available to this class", name)
	}
	if spell.Level() > highestSpellLevel(character.class, character.level) {
		return errors.New("the spell has higher level than the available spell slots")
	}
	// Paladins and rangers have no cantrips in the SRD.
	if spell.Level() == 0 && cantripsKnown(character.class, character.level) == 0 {
		return errors.New("this class can't cast cantrips")
	}
	list := &character.knownSpells
	if prepare {
		list = &character.preparedSpells
	}
	// Adding a spell twice changes nothing, so retrying is harmless.
	if !slices.Contains(*list, name) {
		*list = append(*list, name)
	}
	return nil
}

// CanCastSpells reports whether the character's class and level grant spellcasting.
func (character *Character) CanCastSpells() bool {
	return canCastSpells(character.class, character.level)
}

// IsPreparedCaster reports whether the class prepares spells rather than learning them.
func (character *Character) IsPreparedCaster() bool {
	return isPreparedCaster(character.class)
}

// SpellSlots returns spell slots by spell level, using level zero for cantrips.
func (character *Character) SpellSlots() map[int]int {
	return spellSlots(character.class, character.level)
}
