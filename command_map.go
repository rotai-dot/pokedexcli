package main

import (
	"fmt"
	"github.com/rotai-dot/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config, _ ...string) error {
	if cfg.nextLocationsURL == nil {
		fmt.Println("You are on the last page")
		return nil
	}
	return displayLocations(cfg, *cfg.nextLocationsURL)

}

func commandMapBack(cfg *config, _ ...string) error {
	if cfg.previousLocationsURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	return displayLocations(cfg, *cfg.previousLocationsURL)
}

func displayLocations(cfg *config, url string) error {
	res, err := pokeapi.GetLocations(url)
	if err != nil {
		return err
	}
	for _, location := range res.Results {
		fmt.Println(location.Name)
	}
	cfg.previousLocationsURL = res.Previous
	cfg.nextLocationsURL = res.Next
	return nil
}
