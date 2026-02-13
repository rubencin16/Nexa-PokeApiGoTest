package manager

import (
	"pokeGo/example/pokeapi"
	"strconv"
	"strings"
	"sync"
)

// ListManager manages an in-memory list of Pokemon.
// It is thread-safe.
type ListManager struct {
	mu       sync.Mutex
	pokemons []pokeapi.Pokemon
}

// NewListManager creates a new ListManager.
func NewListManager() *ListManager {
	return &ListManager{
		pokemons: make([]pokeapi.Pokemon, 0),
	}
}

// Add adds a Pokemon to the list.
func (lm *ListManager) Add(p pokeapi.Pokemon) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.pokemons = append(lm.pokemons, p)
}

// Remove removes a Pokemon by Name (case-insensitive) or ID.
func (lm *ListManager) Remove(nameOrID string) bool {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	index := -1
	targetID, err := strconv.Atoi(nameOrID)
	isID := err == nil

	for i, p := range lm.pokemons {
		if isID {
			if p.ID == targetID {
				index = i
				break
			}
		} else {
			if strings.EqualFold(p.Name, nameOrID) {
				index = i
				break
			}
		}
	}

	if index != -1 {
		// Remove element at index
		lm.pokemons = append(lm.pokemons[:index], lm.pokemons[index:]...)
		return true
	}

	return false
}

// List returns a copy of the current list of Pokemon.
func (lm *ListManager) List() []pokeapi.Pokemon {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	// Return a copy to avoid race conditions if the caller modifies the slice
	listCopy := make([]pokeapi.Pokemon, len(lm.pokemons))
	copy(listCopy, lm.pokemons)
	return listCopy
}
