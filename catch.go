package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	)

func commandCatch(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a pokemon name")
	}

	name := args[0]

	// Prevent duplicate catches (recommended)
	if _, exists := cfg.pokedex[name]; exists {
		fmt.Printf("%s is already in your Pokedex\n", name)
		return nil
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + name

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("pokemon not found")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var pokemon Pokemon
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	// Catch logic
	chance := cfg.rng.Intn(pokemon.BaseExperience + 1)

	if caught(chance) {
		cfg.pokedex[name] = pokemon

		if err := savePokedex(cfg.pokedex); err != nil {
			return err
		}

		fmt.Printf("%s was caught!\n", name)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}

func caught(chance int) bool {
	return chance < 40
}