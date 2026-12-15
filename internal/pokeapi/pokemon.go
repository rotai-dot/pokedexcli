package pokeapi

type PokemonDetails struct {
	Name    string `json:"name"`
	BaseExp int    `json:"base_experience"`
	Height  int    `json:"height"`
	Weight  int    `json:"weight"`
	Stats   []Stat `json:"stats"`
	Types   []Type `json:"types"`
}

type Stat struct {
	Stat     NamedResource `json:"stat"`
	BaseStat int           `json:"base_stat"`
	Effort   int           `json:"effort"`
}

type Type struct {
	Type NamedResource `json:"type"`
}

type NamedResource struct {
	Name string `json:"name"`
}

func GetPokemonDetails(name string) (PokemonDetails, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + name
	pokemon := PokemonDetails{}
	err := getJSON(url, &pokemon)
	if err != nil {
		return PokemonDetails{}, err
	}
	return pokemon, nil
}
