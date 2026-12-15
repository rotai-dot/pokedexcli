package main

import (
	"bufio"
	"fmt"
	"github.com/rotai-dot/pokedexcli/internal/pokeapi"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	commands             map[string]cliCommand
	previousLocationsURL *string
	nextLocationsURL     *string
	capturedPokemon      map[string]pokeapi.PokemonDetails
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	output := strings.Fields(text)
	return output
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println(err)
			}
			return
		}
		text := scanner.Text()
		cleanedText := cleanInput(text)
		if len(cleanedText) == 0 {
			continue
		}
		command := cleanedText[0]
		args := cleanedText[1:]
		if userInput, ok := cfg.commands[command]; ok {

			err := userInput.callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}

		} else {
			fmt.Println("Unknown command")
		}
	}
}
