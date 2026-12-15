package pokeapi

import (
	"encoding/json"
	"fmt"
	"github.com/rotai-dot/pokedexcli/internal/pokecache"
	"io"
	"net/http"
	"time"
)

var client = http.Client{
	Timeout: 10 * time.Second,
}

var cache = pokecache.NewCache(5 * time.Minute)

func getJSON(url string, destination any) error {
	body, cacheHit := cache.Get(url)

	if !cacheHit {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return fmt.Errorf("failed to create HTTP request: %w", err)
		}

		res, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("failed to execute HTTP request: %w", err)
		}

		defer res.Body.Close()

		if res.StatusCode < 200 || res.StatusCode > 299 {
			return fmt.Errorf("unexpected HTTP status: %s", res.Status)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
	}

	err := json.Unmarshal(body, destination)
	if err != nil {
		return fmt.Errorf("failed to decode JSON response: %w", err)
	}
	if !cacheHit {
		cache.Add(url, body)
	}

	return nil
}
