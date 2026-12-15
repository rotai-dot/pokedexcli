package main

import (
	"github.com/rotai-dot/pokedexcli/internal/pokeapi"
)

const locationsPerPage int = 20

func main() {

	supportedCommands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Show next locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show previous locations",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Show available Pokemon in an area. Name of area needs to be provided",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a pokemon. Pokemon name needs to be provided",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon that has already been caugth",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows all captured pokemon",
			callback:    commandPokedex,
		},
	}

	nextLocations := pokeapi.InitialLocationsURL(locationsPerPage)
	cfg := config{
		commands:             supportedCommands,
		previousLocationsURL: nil,
		nextLocationsURL:     &nextLocations,
		capturedPokemon:      make(map[string]pokeapi.PokemonDetails),
	}
	startRepl(&cfg)

}
