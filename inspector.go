package main

import (
	"fmt"
)

func getPokemonStats() (pokemonResponse, bool) {
	pokeKey := fmt.Sprintf(config.pokemonFormat, config.currentPokemon)

	pokeStats, ok := pokedex[pokeKey]
	
	return pokeStats, ok
}

func printStats(stats pokemonResponse) {
	fmt.Printf("Name: %s\n", stats.Name)
	fmt.Printf("Height: %d\n", stats.Height)
	fmt.Printf("Weight: %d\n", stats.Weight)
	fmt.Println("Stats:")
	for _, s := range stats.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range stats.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
}
