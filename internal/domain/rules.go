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
	if score < 10 && (score - 10) % 2 != 0 {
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
	return 2 + (level - 1) / 4
}

//normalize makes the names comparable regardless of case and surrounding spaces
func normalize(value string) string {
	//returns the string after trimming the spaces and then converting them to lowercase
	return strings.ToLower(strings.TrimSpace(value))
}

//lookup table for spell slots
//basically shows how many spell slots are there per spell level
//used by bards, clerics, druids, sorcerers and wizards (half casters use it at half their level)

var fullCasterSlots = [21] []int {
	// No slots
	0: {},
	// Levels 1–20 cover the full character-level progression.
    1: {2},
    2: {3},
    3: {4, 2},
    4: {4, 3},
    5: {4, 3, 2},
    6: {4, 3, 3},
    7: {4, 3, 3, 1},
    8: {4, 3, 3, 2},
    9: {4, 3, 3, 3, 1},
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

