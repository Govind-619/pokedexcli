package main

import (
	"fmt"
	"os"
)

func commandExit(cfg *config, args []string) error {
	if err := savePokedex(cfg.pokedex); err != nil {
		fmt.Println("Failed to save pokedex:", err)
	}
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, ags []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	command := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
		}, "help": {
			name:        "help",
			description: "Displays a help message",
		}, "map": {
			name:        "map",
			description: "Provides the next 20 map locations",
		}, "mapb": {
			name:        "mapb",
			description: "Provides the previous 20 map locations",
		}, "explore": {
			name:        "explore <place>",
			description: "Provides the pokemon information in the location",
		}, "catch": {
			name:        "catch <pokemon>",
			description: "Attempt to catch a Pokemon",
		}, "inspect": {
			name:        "inspect",
			description: "Inspect a caught Pokemon",
		}, "pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemon",
		}, "battle": {
			name:        "battle <pokemon>",
			description: "Make Pokemon battle",
		}, "power": {
			name:        "power",
			description: "The evolution list of Pokemon",
		}, "evolve": {
			name:        "evolve <pokemon> <target>",
			description: "Make the pokemon evolve",
		},
	}
	for _, cmd := range command {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandInspect(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a pokemon name")
	}

	name := args[0]

	pokemon, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

func historyFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".pokedex_history"
	}
	return home + "/.pokedex_history"
}
