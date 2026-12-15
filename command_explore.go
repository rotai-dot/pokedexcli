package main

import (
	"fmt"
	"github.com/rotai-dot/pokedexcli/internal/pokeapi"
)

func commandExplore(_ *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("explore requires exactly one location name")
	}
	fmt.Printf("Exploring %s...\n", args[0])
	res, err := pokeapi.GetLocationDetails(args[0])
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, item := range res.PokemonEncounters {
		fmt.Printf(" - %s\n", item.Pokemon.Name)
	}
	return nil
}
