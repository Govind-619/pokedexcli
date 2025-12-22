package main

import (
	"encoding/json"
	"fmt"
	"os"
	)
func loadPokedex() (map[string]Pokemon, error) {
	file, err := os.Open(pokedexFile)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]Pokemon), nil
		}
		return nil, err
	}
	defer file.Close()

	var pokedex map[string]Pokemon
	if err := json.NewDecoder(file).Decode(&pokedex); err != nil {
		return nil, err
	}

	return pokedex, nil
}

func savePokedex(pokedex map[string]Pokemon) error {
	file, err := os.Create(pokedexFile)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(pokedex)
}

func commandPokedex(cfg *config, args []string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Your Pokedex is empty.")
		return nil
	}

	fmt.Println("Your Pokedex:")

	for name := range cfg.pokedex {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}