package domain

import "strings"

//Converts ability score into its modifier
//A score of 10 gives a modifier of 0; every 2 points above or below 10 changes the modifier by 1.
//The function also handles negative results correctly, because Go’s integer division truncates toward zero rather than rounding down.
func AbilityModifier(score int) int {
	//calculates the initial modifier
	modifier := (score - 10) / 2
	//Checks whether the score is below 10 and the difference from 10 is odd
	//Those are the cases where truncation gives a result one higher than flooring should.
	if score < 10 && (score-10)%2 != 0 {
		//subtracts 1 to correct the result
		modifier--
	}
	return modifier
}

func ProficiencyBonus(level int) int {
	//for levels below 1 there is no bonus
	if level < 1 {
		return 0
	}
	//Calculates the bonus: it starts at 2 and increases by 1 for every four levels. Subtracting 1 puts levels into the intended groups:
	//Levels 1–4: +2
	// Levels 5–8: +3
	// Levels 9–12: +4
	// Levels 13–16: +5
	// Levels 17–20: +6
	return 2 + (level-1)/4
}

//normalize makes the names comparable regardless of case and surrounding spaces
//made public so it can also be used in infrastructure
func Normalize(value string) string {
	//returns the string after trimming the spaces and then converting them to lowercase
	return strings.ToLower(strings.TrimSpace(value))
}

//lookup table for spell slots
//basically shows how many spell slots are there per spell level
//used by bards, clerics, druids, sorcerers and wizards (half casters use it at half their level)
//merry christmas (this kind of looks like a christmas tree)
var fullCasterSlots = [21][]int{
	// No slots
	0: {},
	// Levels 1–20 cover the full character-level progression.
	1:  {2},
	2:  {3},
	3:  {4, 2},
	4:  {4, 3},
	5:  {4, 3, 2},
	6:  {4, 3, 3},
	7:  {4, 3, 3, 1},
	8:  {4, 3, 3, 2},
	9:  {4, 3, 3, 3, 1},
	10: {4, 3, 3, 3, 2},
	11: {4, 3, 3, 3, 2, 1},
	12: {4, 3, 3, 3, 2, 1},
	13: {4, 3, 3, 3, 2, 1, 1},
	14: {4, 3, 3, 3, 2, 1, 1},
	15: {4, 3, 3, 3, 2, 1, 1, 1},
	16: {4, 3, 3, 3, 2, 1, 1, 1},
	17: {4, 3, 3, 3, 2, 1, 1, 1, 1},
	18: {4, 3, 3, 3, 3, 1, 1, 1, 1},
	19: {4, 3, 3, 3, 3, 2, 1, 1, 1},
	20: {4, 3, 3, 3, 3, 2, 2, 1, 1},
}

//spellSlots returns a map of spell level to the number of slots a character has (depending on class and level)
//map stores pairs of keys and values (key is used to look up value)
//key: spell level; value: hoe many spell slots the character has at that level
func spellSlots(class string, level int) map[int]int {
	//disqualifying characters that based on the class/level cannot cast spells
	if !canCastSpells(class, level) {
		return nil
	}
	//caps the level at 20, the highest level represented by rules table
	level = min(level, 20)
	//creates an empty map to hold the results
	slots := map[int]int{}
	//Gets how many cantrips the class knows. If it’s more than zero, stores that count under key 0.
	if cantrips := cantripsKnown(class, level); cantrips > 0 {
		slots[0] = cantrips
	}
	//checks class name after normalizing
	switch Normalize(class) {
	// warlocks use a separate Pact Magic progression
	case "warlock":
		//getting slow cout nad slot level, storing them in the map and then immediatelly returning them
		count, slotLevel := pactMagicSlots(level)
		slots[slotLevel] = count
		return slots
	//paladinds and rangers are half-casters (their caster level is half their character level rounded up)
	case "paladin", "ranger":
		//adjusted level used for the slot lookup
		level = (level + 1) / 2
	}
	//reads slot counts for that caster level from the full-caster table
	for index, count := range fullCasterSlots[level] {
		//the first table entry is for 1st level slots, so this converts its zero-based index to the spell level
		//f.ex. a row starting {4, 3} adds 4 slots at key 1 and 3 at key 2
		slots[index+1] = count
	}
	//returns a completed map (f.ex. map[0:3 1:4 2:2]: 3 cantrips, 4 first-level slots and 2 second-level slots)
	return slots
}

// pactMagicSlots returns the warlock's slot count and slot level.
//Warlocks use a different spellcasting feature in this game’s D&D 5e rules: Pact Magic
//have a smaller number of slots, and those slots rise in level as the warlock advances.
//f.ex a level 5 warlock has two 3rd-level slots, rather than a mix of lower-level slots like a typical full caster.
func pactMagicSlots(level int) (count, slotLevel int) {
	switch {
	case level >= 17:
		return 4, 5
	case level >= 11:
		return 3, 5
	case level >= 9:
		return 2, 5
	case level >= 7:
		return 2, 4
	case level >= 5:
		return 2, 3
	case level >= 3:
		return 2, 2
	case level >= 2:
		return 2, 1
	default:
		return 1, 1
	}
}

// cantripsKnown returns the cantrips known from the SRD class tables.
//uses both class and level to determine the number of cantrips known
func cantripsKnown(class string, level int) int {
	// Cantrips known at levels 1, 4 and 10.
	var table [3]int
	switch Normalize(class) {
	case "bard", "druid", "warlock":
		table = [3]int{2, 3, 4}
	case "cleric", "wizard":
		table = [3]int{3, 4, 5}
	case "sorcerer":
		table = [3]int{4, 5, 6}
	default:
		return 0
	}
	switch {
	case level >= 10:
		return table[2]
	case level >= 4:
		return table[1]
	case level >= 1:
		return table[0]
	default:
		return 0
	}
}

// canCastSpells reports whether a class has spellcasting at a level.
func canCastSpells(class string, level int) bool {
	switch Normalize(class) {
	//these classes can cast from level 1 and above
	case "bard", "cleric", "druid", "sorcerer", "warlock", "wizard":
		return level >= 1
	//these classes can cast from level 2 and above
	case "paladin", "ranger":
		return level >= 2
	//other classes can't cast spells
	default:
		return false
	}
}

// spellcastingAbility returns the ability a class casts spells with, or "".
func spellcastingAbility(class string) string {
	switch Normalize(class) {
	case "bard", "paladin", "sorcerer", "warlock":
		return "charisma"
	case "cleric", "druid", "ranger":
		return "wisdom"
	case "wizard":
		return "intelligence"
	default:
		return ""
	}
}

//Spellcasting is what a class can do with spells at one level (from SDR class tables)
//used before character exists (creation form) or while being edited as error protection
type Spellcasting struct {
	// "" for classes without spellcasting
	Ability string
	// true for classes that prepare instead of learn spells
	Prepares bool
	// slots by spell level, 0 = cantrips known; nil = can't cast
	Slots map[int]int
}

// SpellcastingFor returns the spellcasting of a class at a level.
func SpellcastingFor(class string, level int) Spellcasting {
	return Spellcasting{
		Ability:  spellcastingAbility(class),
		Prepares: isPreparedCaster(class),
		Slots:    spellSlots(class, level),
	}
}

// isPreparedCaster reports whether a class prepares spells rather than learning them.
func isPreparedCaster(class string) bool {
	switch Normalize(class) {
	case "cleric", "druid", "paladin", "wizard":
		return true
	default:
		return false
	}
}

// highestSpellLevel returns the highest spell level the class can cast
// higher slot can always cast a lower-level spell (warlock Pact Magic)
func highestSpellLevel(class string, level int) int {
	highest := 0
	for spellLevel := range spellSlots(class, level) {
		highest = max(highest, spellLevel)
	}
	return highest
}

// armorClass applies the SRD armor table, Unarmored Defense and a shield.
//result is the character's AC (Armor Class), their overall defense
func armorClass(class, armor string, hasShield bool, dexterity, constitution, wisdom int) int {
	dex := AbilityModifier(dexterity)
	result := 10 + dex
	switch Normalize(armor) {
	case "padded armor", "leather armor":
		result = 11 + dex
	case "studded leather armor":
		result = 12 + dex
	case "hide armor":
		result = 12 + min(dex, 2)
	case "chain shirt":
		result = 13 + min(dex, 2)
	case "scale mail", "breastplate":
		result = 14 + min(dex, 2)
	case "half plate", "half plate armor":
		result = 15 + min(dex, 2)
	case "ring mail":
		result = 14
	case "chain mail":
		result = 16
	case "splint armor":
		result = 17
	case "plate armor":
		result = 18
	case "":
		// Unarmored Defense: barbarians may use a shield, monks may not.
		switch Normalize(class) {
		case "barbarian":
			result += AbilityModifier(constitution)
		case "monk":
			if !hasShield {
				result += AbilityModifier(wisdom)
			}
		}
	}
	if hasShield && Normalize(class) != "monk" {
		result += 2
	}
	return result
}

// backgroundSkills returns the skills granted by a background. The SRD only contains the Acolyte background.
func backgroundSkills(background string) []string {
	if Normalize(background) == "acolyte" {
		return []string{"insight", "religion"}
	}
	return nil
}

// Skills lists the eighteen SRD skills in alphabetical order with the ability each one uses.
//f.ex. a Performance check uses the character’s Charisma modifier
var Skills = []struct{ Name, Ability string }{
	{"acrobatics", "dexterity"}, {"animal handling", "wisdom"}, {"arcana", "intelligence"},
	{"athletics", "strength"}, {"deception", "charisma"}, {"history", "intelligence"},
	{"insight", "wisdom"}, {"intimidation", "charisma"}, {"investigation", "intelligence"},
	{"medicine", "wisdom"}, {"nature", "intelligence"}, {"perception", "wisdom"},
	{"performance", "charisma"}, {"persuasion", "charisma"}, {"religion", "intelligence"},
	{"sleight of hand", "dexterity"}, {"stealth", "dexterity"}, {"survival", "wisdom"},
}

// skillAbility returns the ability a skill uses, or "" for an unknown skill.
func skillAbility(skill string) string {
	for _, entry := range Skills {
		if entry.Name == Normalize(skill) {
			return entry.Ability
		}
	}
	return ""
}
