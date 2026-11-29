package domain

import "slices"

// abilityScore returns the score of an ability by its full name, or 10 (a +0 modifier) for an unknown name.
func (character *Character) abilityScore(ability string) int {
	scores := character.scores
	switch Normalize(ability) {
	case "strength":
		return scores.Str
	case "dexterity":
		return scores.Dex
	case "constitution":
		return scores.Con
	case "intelligence":
		return scores.Int
	case "wisdom":
		return scores.Wis
	case "charisma":
		return scores.Cha
	default:
		return 10
	}
}

// IsProficient reports whether the character is proficient in a skill.
func (character *Character) IsProficient(skill string) bool {
	return slices.Contains(character.skillProficiencies, Normalize(skill))
}

// SkillModifier is the modifier of the skill's ability, plus the proficiency
// bonus when the character is proficient in the skill.
func (character *Character) SkillModifier(skill string) int {
	modifier := AbilityModifier(character.abilityScore(skillAbility(skill)))
	if character.IsProficient(skill) {
		modifier += character.ProficiencyBonus()
	}
	return modifier
}

// SkillModifiers returns the modifier of every SRD skill by skill name.
func (character *Character) SkillModifiers() map[string]int {
	modifiers := make(map[string]int, len(Skills))
	for _, skill := range Skills {
		modifiers[skill.Name] = character.SkillModifier(skill.Name)
	}
	return modifiers
}

// Initiative is the Dexterity modifier.
func (character *Character) Initiative() int {
	return AbilityModifier(character.scores.Dex)
}

// PassivePerception is 10 + Wisdom modifier, plus the proficiency bonus when
// the character is proficient in Perception (SRD "passive Wisdom (Perception)").
func (character *Character) PassivePerception() int {
	return 10 + character.SkillModifier("perception")
}

// SpellcastingAbility returns the governing ability name and score for the class.
func (character *Character) SpellcastingAbility() (string, int) {
	scores := character.scores
	switch ability := spellcastingAbility(character.class); ability {
	case "charisma":
		return ability, scores.Cha
	case "wisdom":
		return ability, scores.Wis
	case "intelligence":
		return ability, scores.Int
	default:
		return "", 0
	}
}

// SpellSaveDC is 8 + proficiency bonus + spellcasting ability modifier, or 0
// when the character can't cast spells.
func (character *Character) SpellSaveDC() int {
	if !character.CanCastSpells() {
		return 0
	}
	return 8 + character.SpellAttackBonus()
}

// SpellAttackBonus is proficiency bonus + spellcasting ability modifier, or 0
// when the character can't cast spells.
func (character *Character) SpellAttackBonus() int {
	if !character.CanCastSpells() {
		return 0
	}
	_, score := character.SpellcastingAbility()
	return character.ProficiencyBonus() + AbilityModifier(score)
}
