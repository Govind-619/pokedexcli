package main

import (
	"testing"
)

import (
		"math/rand"
	)

func TestCommandCatch_NoArgs(t *testing.T) {
	cfg := &config{
		pokedex: make(map[string]Pokemon),
	}

	err := commandCatch(cfg, []string{})
	if err == nil {
		t.Fatal("expected error when no pokemon name is provided")
	}
}

func TestCommandCatch_DuplicatePokemon(t *testing.T) {
	cfg := &config{
		pokedex: map[string]Pokemon{
			"pikachu": {Name: "pikachu"},
		},
	}

	err := commandCatch(cfg, []string{"pikachu"})
	if err != nil {
		t.Fatal(err)
	}

	if len(cfg.pokedex) != 1 {
		t.Fatal("duplicate pokemon should not be added")
	}
}

func attemptCatch(cfg *config, name string, pokemon Pokemon) bool {
	chance := cfg.rng.Intn(pokemon.BaseExperience + 1)
	return chance < 40
}

func TestCaught_Success(t *testing.T) {
	if !caught(10) {
		t.Fatal("expected pokemon to be caught")
	}
}


func TestCaught_Escape(t *testing.T) {
	if caught(50) {
		t.Fatal("expected pokemon to escape")
	}
}


func TestCatch_AddsPokemonOnlyOnSuccess(t *testing.T) {
	cfg := &config{
		pokedex: make(map[string]Pokemon),
		rng:     rand.New(rand.NewSource(1)),
	}

	p := Pokemon{Name: "pikachu", BaseExperience: 50}

	if attemptCatch(cfg, "pikachu", p) {
		cfg.pokedex[p.Name] = p
	}

	if _, ok := cfg.pokedex["pikachu"]; !ok {
		t.Fatal("pokemon should be added on success")
	}
}


