package main

import (
	"fmt"
	"github.com/rotai-dot/pokedexcli/internal/pokeapi"
	"math"
	"math/rand"
)

// constants for hill function
const (
	pMin float64 = 0.12
	x0   float64 = 120
	p    float64 = 2
)

func catchProbability(baseExp int) float64 {
	num := 1.00 - pMin
	denom := 1 + math.Pow(float64(baseExp)/x0, p)
	return pMin + num/denom
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("catch requires exactly one pokemon name")
	}
	pokemon, err := pokeapi.GetPokemonDetails(args[0])
	if err != nil {
		return err
	}

	if _, ok := cfg.capturedPokemon[pokemon.Name]; ok {
		return fmt.Errorf("%s is already on the pokedex!", pokemon.Name)
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if rand.Float64() < catchProbability(pokemon.BaseExp) {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		fmt.Println("You may now inspect it with the inspect command")
		cfg.capturedPokemon[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	return nil
}
