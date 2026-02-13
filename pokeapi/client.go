package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const BaseURL = "https://pokeapi.co/api/v2/pokemon/"

// GetPokemonList fetches a list of Pokemon.
// Default limit is 20 if passed as 0.
func GetPokemonList(limit int) ([]Pokemon, error) {
	if limit == 0 {
		limit = 20
	}

	url := fmt.Sprintf("%s?limit=%d", BaseURL, limit)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pokemon list: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api returned status: %s", resp.Status)
	}

	var listResp PokemonListResponse
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var pokemons []Pokemon
	for _, result := range listResp.Results {
		// Extract ID from URL for the list items
		// URL format: https://pokeapi.co/api/v2/pokemon/1/
		parts := strings.Split(result.URL, "/")
		idStr := parts[len(parts)-1]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			// fallback/skip if ID parsing fails, though it shouldn't
			continue
		}
		pokemons = append(pokemons, Pokemon{
			Name: result.Name,
			ID:   id,
		})
	}

	return pokemons, nil
}

// GetPokemon fetches a specific Pokemon by name or ID.
func GetPokemon(nameOrID string) (Pokemon, error) {
	url := fmt.Sprintf("%s%s", BaseURL, nameOrID)
	resp, err := http.Get(url)
	if err != nil {
		return Pokemon{}, fmt.Errorf("failed to fetch pokemon: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Pokemon{}, fmt.Errorf("api returned status: %s", resp.Status)
	}

	var p Pokemon
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return Pokemon{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return p, nil
}
