package main
import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	)

func commandMap(cfg *config, args []string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.next != nil {
		url = *cfg.next
	}

	var body []byte
	if cached, ok := cfg.cache.Get(url); ok {
		body = cached
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch locations")
		}

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, body)
	}

	var data locationAreaResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	for _, area := range data.Results {
		fmt.Println(area.Name)
	}

	cfg.next = data.Next
	cfg.previous = data.Previous

	return nil
}

func commandMapB(cfg *config, args []string) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.previous

	var body []byte
	if cached, ok := cfg.cache.Get(url); ok {
		body = cached
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("failed to fetch locations")
		}

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, body)
	}

	var data locationAreaResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	for _, area := range data.Results {
		fmt.Println(area.Name)
	}

	cfg.next = data.Next
	cfg.previous = data.Previous

	return nil
}