package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/Govind-619/pokedexcli/internal/pokecache"
	"github.com/chzyer/readline"
)

func main() {
	command := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		}, "help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		}, "map": {
			name:        "map",
			description: "Provides the next 20 map locations",
			callback:    commandMap,
		}, "mapb": {
			name:        "mapb",
			description: "Provides the previous 20 map locations",
			callback:    commandMapB,
		}, "explore": {
			name:        "explore",
			description: "Provides the pokemon information in the location",
			callback:    commandExplore,
		}, "catch": {
			name:        "catch",
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		}, "inspect": {
			name:        "inspect",
			description: "Inspect a caught Pokemon",
			callback:    commandInspect,
		}, "pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemon",
			callback:    commandPokedex,
		}, "battle": {
			name:        "battle",
			description: "Make Pokemon battle",
			callback:    commandBattle,
		}, "power": {
			name:        "power",
			description: "The evolution list of Pokemon",
			callback:    commandPower,
		}, "evolve": {
			name:        "evolve",
			description: "Make the pokemon evolve",
			callback:    commandEvolve,
		},
	}
	pokedex, err := loadPokedex()
	if err != nil {
		fmt.Println("Failed to load pokedex:", err)
		return
	}

	cfg := &config{
		cache:   pokecache.NewCache(5 * time.Second),
		pokedex: pokedex,
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          "Pokedex > ",
		HistoryFile:     historyFilePath(),
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	for {
		line, err := rl.Readline()
		if err != nil { // Ctrl+D / Ctrl+C
			break
		}

		input := cleanInput(line)
		if len(input) < 1 {
			continue
		}
		cmd, ok := command[input[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := cmd.callback(cfg, input[1:]); err != nil {
			fmt.Println(err)
		}
	}
}
