package pokeapi

import (
	"fmt"
)

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type LocationsResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationAreaDetails struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name string `json:"name"`
}

func InitialLocationsURL(limit int) string {
	return fmt.Sprintf("https://pokeapi.co/api/v2/location-area/?offset=0&limit=%d", limit)
}

func GetLocations(url string) (LocationsResponse, error) {
	var response LocationsResponse
	err := getJSON(url, &response)
	if err != nil {
		return LocationsResponse{}, err
	}
	return response, nil
}

func GetLocationDetails(location string) (LocationAreaDetails, error) {
	var response LocationAreaDetails
	url := "https://pokeapi.co/api/v2/location-area/" + location
	err := getJSON(url, &response)
	if err != nil {
		return LocationAreaDetails{}, err
	}
	return response, nil
}
