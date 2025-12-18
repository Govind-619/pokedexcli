package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/Govind-619/pokedexcli/internal/pokecache"
)

const pokedexFile = "pokedex.json"

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	next     *string
	previous *string
	cache    *pokecache.Cache
	pokedex  map[string]Pokemon
	rng      *rand.Rand
}

type Pokemon struct {
	Name           string `json:"name"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	BaseExperience int    `json:"base_experience"`

	Stats []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`

	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

type locationAreaResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

type exploreResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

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

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex >")
		if !scanner.Scan() {
			return
		}
		input := cleanInput(scanner.Text())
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
		},
	}
	for _, cmd := range command {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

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

	if chance < 40 {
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
