package main

import(
	"github.com/rotai-dot/pokedexcli/internal/pokeapi"
	"fmt"
)
func commandMap(cfg *config) error{
	if cfg.nextLocationsURL == nil {
		fmt.Println("You are on the last page")
		return nil
	}
	res, err :=  pokeapi.GetLocations(*cfg.nextLocationsURL)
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