//entry point and command dispatch
package main

import (
	//formatted input/output, including printed usage text, prompts, and error messages.
	"fmt"
	//accesses command-line arguments, environment variables, standard input/output, and process exit codes.
	"os"
)

func usage() {
	fmt.Printf(`Usage:
  %s create -name CHARACTER_NAME -race RACE -class CLASS -level N -str N -dex N -con N -int N -wis N -cha N
  %s view -name CHARACTER_NAME
  %s list
  %s delete -name CHARACTER_NAME
  %s equip -name CHARACTER_NAME -weapon WEAPON_NAME -slot SLOT
  %s equip -name CHARACTER_NAME -armor ARMOR_NAME
  %s equip -name CHARACTER_NAME -shield SHIELD_NAME
  %s learn-spell -name CHARACTER_NAME -spell SPELL_NAME
  %s prepare-spell -name CHARACTER_NAME -spell SPELL_NAME 
`, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	commands := map[string]func([]string) int{
		"serve":         runServe,
		"create":        runCreate,
		"view":          runView,
		"list":          runList,
		"delete":        runDelete,
		"equip":         runEquip,
		"unequip":       runUnequip,
		"enrich":        runEnrich,
		"learn-spell":   func(args []string) int { return runSpell("learn-spell", args, false) },
		"prepare-spell": func(args []string) int { return runSpell("prepare-spell", args, true) },
		"level":         runLevel,
	}
	run, ok := commands[os.Args[1]]
	if !ok {
		usage()
		os.Exit(2)
	}
	os.Exit(run(os.Args[2:]))
}
