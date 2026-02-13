package pokeapi

// Pokemon represents a Pokemon with a name and an ID.
// The ID might require a separate fetch if not provided in the list response,
// but for "specific pokemon" calls it will be there.
// For list calls, the results usually contain name and url.
type Pokemon struct {
	Name string `json:"poke_name"`
	ID   int    `json:"id"`
}

// PokemonListResponse represents the response from the resource list endpoint.
type PokemonListResponse struct {
	Count    int           `json:"count"`
	Next     *string       `json:"next"`
	Previous *string       `json:"previous"`
	Results  []PokemonListResult `json:"results"`
}

// PokemonListResult represents a single item in the list response.
type PokemonListResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
