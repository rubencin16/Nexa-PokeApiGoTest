package main

import (
	"fmt"
	"log"
	"pokeGo/example/manager"
	"pokeGo/example/pokeapi"
)

func main() {
	// 1. Fetch initial list of Pokemon (default 20)
	fmt.Println("Fetching initial list of Pokemon...")
	initialList, err := pokeapi.GetPokemonList(20)
	if err != nil {
		log.Fatalf("Failed to get pokemon list: %v", err)
	}
	fmt.Printf("Fetched %d pokemon.\n", len(initialList))

	// 2. Initialize Manager and add fetched pokemon
	mgr := manager.NewListManager()
	for i := 0; i <= len(initialList); i++ {
		p := initialList[i]
		mgr.Add(p)
	}

	// 3. Fetch a specific pokemon (e.g., "pikachu")
	targetPokemonName := "pikachu"
	fmt.Printf("Fetching specific pokemon: %s...\n", targetPokemonName)
	pikachu, err := pokeapi.GetPokemon(targetPokemonName)
	if err != nil {
		log.Printf("Failed to fetch %s: %v\n", targetPokemonName, err)
	} else {
		fmt.Printf("Fetched: %s (ID: %d)\n", pikachu.Name, pikachu.ID)
		mgr.Add(pikachu)
		fmt.Println("Added to list.")
	}

	// 4. Print current list
	printList(mgr)

	// 5. Remove a pokemon (e.g., ID 1 - Bulbasaur usually)
	idToRemove := "1"
	fmt.Printf("Removing pokemon with ID %s...\n", idToRemove)
	if mgr.Remove(idToRemove) {
		fmt.Println("Successfully removed.")
	} else {
		fmt.Println("Failed to remove (not found).")
	}

	// 6. Remove a pokemon by name (e.g., "charmander")
	nameToRemove := "charmander"
	fmt.Printf("Removing pokemon with Name %s...\n", nameToRemove)
	if mgr.Remove(nameToRemove) {
		fmt.Println("Successfully removed.")
	} else {
		fmt.Println("Failed to remove (not found).")
	}

	// 7. Print final list
	printList(mgr)
}

func printList(mgr *manager.ListManager) {
	list := mgr.List()
	fmt.Printf("\n--- Current Pokemon List (%d items) ---\n", len(list))
	for _, p := range list {
		fmt.Printf("- %s (ID: %d)\n", p.Name, p.ID)
	}
	fmt.Println("---------------------------------------")
}
