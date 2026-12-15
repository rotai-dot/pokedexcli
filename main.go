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
			description: "Show available Pokemon in an area. Name of area need to be provided",
			callback:    commandExplore,
		},
	}

	nextLocations := pokeapi.InitialLocationsURL(locationsPerPage)
	cfg := config{
		commands:             supportedCommands,
		previousLocationsURL: nil,
		nextLocationsURL:     &nextLocations,
	}
	startRepl(&cfg)

}
