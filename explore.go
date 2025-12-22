package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)
	

	
func commandExplore(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a location area")
	}

	area := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + area

	fmt.Printf("Exploring %s...\n", area)
	fmt.Println("Found Pokemon:")

	var body []byte

	// 1. Check cache first
	if cached, ok := cfg.cache.Get(url); ok {
		body = cached
	} else {
		// 2. Fetch from API
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to explore location")
		}

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		// 3. Store in cache
		cfg.cache.Add(url, body)
	}

	var data exploreResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	for _, encounter := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}