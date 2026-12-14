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
