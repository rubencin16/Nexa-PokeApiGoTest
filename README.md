# PokeAPI Go Technical Test

Welcome to the Nexa PokeAPI Technical Test!

This project is a simple Go application that interacts with the [PokeAPI](https://pokeapi.co/) to fetch, list, and manage Pokemon data. However, the current codebase contains several bugs and errors that prevent it from working correctly.

**Your task is to identify and fix these issues to restore the intended functionality.**

## Context

The application is supposed to:
1.  Fetch an initial list of 20 Pokemon from the API.
2.  Store them in an in-memory thread-safe list manager.
3.  Fetch a specific Pokemon ("pikachu") and add it to the list.
4.  Remove a Pokemon by ID ("1").
5.  Remove a Pokemon by Name ("charmander").
6.  Print the list state at various stages.

## Desired Output

When the application is fixed and running correctly, the output should look similar to this:

```text
Fetching initial list of Pokemon...
Fetched 20 pokemon.
Fetching specific pokemon: pikachu...
Fetched: pikachu (ID: 25)
Added to list.

--- Current Pokemon List (21 items) ---
- bulbasaur (ID: 1)
- ivysaur (ID: 2)
- venusaur (ID: 3)
...
- pikachu (ID: 25)
---------------------------------------
Removing pokemon with ID 1...
Successfully removed.
Removing pokemon with Name charmander...
Successfully removed.

--- Current Pokemon List (19 items) ---
- ivysaur (ID: 2)
- venusaur (ID: 3)
...
---------------------------------------
```

## Instructions

1.  **Clone the repository**.
2.  **Run the application** using `go run main.go`.
3.  **Debug**: You will likely encounter panics, logic errors, or incorrect output.
4.  **Fix**: Modify the code to resolve the issues.
5.  **Verify**: Ensure the final output matches the "Desired Output" logic (Pokemon names and IDs should be correct, and removal operations should work).

## Hints

- Check `main.go` for how the flow is orchestrated.
- Look into `pokeapi` package for data fetching and parsing.
- Look into `manager` package for state management logic.
- Pay attention to JSON parsing, URL string manipulation, slice operations, and loop boundaries.

Good luck!
