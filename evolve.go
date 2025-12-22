package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const requiredBattlePoints = 100

// =======================
// Public API
// =======================

// Used by `power` command
func CanEvolve(p Pokemon) (bool, []string, error) {
	if p.BattlePoints < requiredBattlePoints {
		return false, nil, nil
	}

	root, err := fetchEvolutionChain(p.Name)
	if err != nil {
		return false, nil, err
	}

	next := findNextEvolutions(root, p.Name)
	if len(next) == 0 {
		return false, nil, nil // final stage
	}

	return true, next, nil
}

// Used by `evolve` command
func EvolvePokemon(cfg *config, name string, choice string) error {
	name = strings.ToLower(name)
	choice = strings.ToLower(choice)

	// 1. Ensure pokemon exists in pokedex
	p, ok := cfg.pokedex[name]
	if !ok {
		return fmt.Errorf("you have not caught %s", name)
	}

	// 2. Check eligibility and possible evolutions
	canEvolve, next, err := CanEvolve(p)
	if err != nil {
		return err
	}
	if !canEvolve {
		return fmt.Errorf("%s cannot evolve right now", name)
	}

	// 3. Validate branching evolution choice
	valid := false
	for _, n := range next {
		if n == choice {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid evolution choice: %s", choice)
	}

	// 4. Fetch evolved Pokémon data (important!)
	newPokemon, err := fetchPokemon(choice)
	if err != nil {
		return err
	}

	// 5. Reset evolution-specific state
	newPokemon.BattlePoints = 0

	// 6. Replace old pokemon with evolved one
	delete(cfg.pokedex, name)
	cfg.pokedex[choice] = newPokemon

	// 7. Persist pokedex
	if cfg.save != nil {
		if err := cfg.save(); err != nil {
			return err
		}
	}

	fmt.Printf("%s evolved into %s!\n", name, choice)
	return nil
}

// =======================
// Evolution Chain Fetch
// =======================

type pokemonSpeciesResponse struct {
	EvolutionChain struct {
		URL string `json:"url"`
	} `json:"evolution_chain"`
}

type evolutionChainResponse struct {
	Chain chainNode `json:"chain"`
}

type chainNode struct {
	Species struct {
		Name string `json:"name"`
	} `json:"species"`
	EvolvesTo []chainNode `json:"evolves_to"`
}

func fetchEvolutionChain(pokemonName string) (chainNode, error) {
	// Step 1: fetch pokemon → species URL
	resp, err := http.Get("https://pokeapi.co/api/v2/pokemon/" + pokemonName)
	if err != nil {
		return chainNode{}, err
	}
	defer resp.Body.Close()

	var pokemonResp struct {
		Species struct {
			URL string `json:"url"`
		} `json:"species"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pokemonResp); err != nil {
		return chainNode{}, err
	}

	// Step 2: fetch species → evolution chain URL
	resp, err = http.Get(pokemonResp.Species.URL)
	if err != nil {
		return chainNode{}, err
	}
	defer resp.Body.Close()

	var speciesResp pokemonSpeciesResponse
	if err := json.NewDecoder(resp.Body).Decode(&speciesResp); err != nil {
		return chainNode{}, err
	}

	// Step 3: fetch evolution chain
	resp, err = http.Get(speciesResp.EvolutionChain.URL)
	if err != nil {
		return chainNode{}, err
	}
	defer resp.Body.Close()

	var evoResp evolutionChainResponse
	if err := json.NewDecoder(resp.Body).Decode(&evoResp); err != nil {
		return chainNode{}, err
	}

	return evoResp.Chain, nil
}

// =======================
// Helpers (PURE)
// =======================

func findNextEvolutions(node chainNode, current string) []string {
	if node.Species.Name == strings.ToLower(current) {
		var res []string
		for _, evo := range node.EvolvesTo {
			res = append(res, evo.Species.Name)
		}
		return res
	}

	for _, evo := range node.EvolvesTo {
		if res := findNextEvolutions(evo, current); len(res) > 0 {
			return res
		}
	}

	return nil
}

func commandEvolve(cfg *config, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: evolve <pokemon> <target>")
	}

	return EvolvePokemon(cfg, args[0], args[1])
}

func commandPower(cfg *config, args []string) error {
	fmt.Println("Eligible Pokémon for evolution:")

	found := false
	for _, p := range cfg.pokedex {
		can, next, err := CanEvolve(p)
		if err != nil || !can {
			continue
		}

		found = true
		fmt.Printf("- %s → %s\n", p.Name, strings.Join(next, ", "))
	}

	if !found {
		fmt.Println("No Pokémon can evolve right now.")
	}

	return nil
}

func fetchPokemon(name string) (Pokemon, error) {
	resp, err := http.Get("https://pokeapi.co/api/v2/pokemon/" + name)
	if err != nil {
		return Pokemon{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Pokemon{}, fmt.Errorf("pokemon not found")
	}

	var p Pokemon
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return Pokemon{}, err
	}

	p.Name = strings.ToLower(p.Name)
	return p, nil
}

func commandBattle(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: battle <pokemon> [pokemon...]")
	}

	const battleReward = 20
	anySuccess := false

	for _, rawName := range args {
		name := strings.ToLower(rawName)

		p, ok := cfg.pokedex[name]
		if !ok {
			fmt.Printf(" %s is not in your pokedex\n", name)
			fmt.Printf("Skipping %s: not in your pokedex\n", name)
			continue
		}

		p.BattlePoints += battleReward
		cfg.pokedex[name] = p
		anySuccess = true

		fmt.Printf(
			"%s battled and earned %d battle points (total: %d)\n",
			name,
			battleReward,
			p.BattlePoints,
		)

		// Optional evolution hint
		can, next, err := CanEvolve(p)
		if err == nil && can {
			fmt.Printf(
				"→ %s can now evolve into: %s\n",
				name,
				strings.Join(next, ", "),
			)
		}
	}

	// Persist only once (important)
	if anySuccess && cfg.save != nil {
		if err := cfg.save(); err != nil {
			return err
		}
	}

	if !anySuccess {
		return fmt.Errorf("no valid pokemon were battled")
	}

	return nil
}
