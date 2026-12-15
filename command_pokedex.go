package main

import "fmt"

func commandPokedex(cfg *config, args ...string) error {
	if len(args) != 0 {
		return fmt.Errorf("pokedex does not accept any arguments")
	}

	if len(cfg.capturedPokemon) == 0{
		fmt.Println("your pokedex is empty. Go catch 'em all!")
		return nil
	}
	fmt.Println("Your Pokedex:")

	for pokemon := range cfg.capturedPokemon {
		fmt.Printf(" - %s\n", pokemon)
	}
	return nil
}
