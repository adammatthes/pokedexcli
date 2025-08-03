package main

import (
	"fmt"
	"bufio"
	"os"
)

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for command, values := range commands {
		fmt.Printf("%s: %s\n", command, values.description)
	}
	return nil
}

func commandMap() error {
	locationData := getPokeLoc()
	updateConfig(20)
	for _, result := range locationData.Results {
		fmt.Printf("%v\n", result.Name)
	}
	return nil
}

func commandMapB() error {
	if getCurrentOffset() >= 20 {
		updateConfig(-20)
	}
	locationData := getPokeLoc()
	
	for _, result := range locationData.Results {
		fmt.Printf("%v\n", result.Name)
	}
	return nil
}

func commandExplore() error {
	locationData := findByName()

	fmt.Printf("Exploring %s\nFound Pokemon:\n", locationData.Location.Name)

	for _, result := range locationData.PokemonEncounters {
		fmt.Printf("- %v\n", result.Pokemon.Name)
	}
	
	return nil
}

func commandCatch() error {
	fmt.Printf("Throwing a Pokeball at %s...\n", config.currentPokemon)
	pokemon, ok := catchPokemon()
	if !ok {
		fmt.Printf("%s escaped!\n", config.currentPokemon)
		return nil
	}

	fmt.Printf("%s was caught!\n", config.currentPokemon)
	pokedex[fmt.Sprintf(config.pokemonFormat, config.currentPokemon)] = pokemon

	return nil
}

func commandInspect() error {
	pokeStats, ok := getPokemonStats()
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	printStats(pokeStats)
	return nil
}

func commandPokedex() error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}

type cliCommand struct {
	name string
	description string
	callback func() error
}

var commands = map[string]cliCommand{}

func init() {
	commands = map[string]cliCommand{
	"exit": {
		name: "exit",
		description: "Exit the Pokedex",
		callback: commandExit,
	},
	"help": {
		name: "help",
		description: "Displays a help message",
		callback: commandHelp,
	},
	"map": {
		name: "map",
		description: "Displays the next 20 locations",
		callback: commandMap,
	},
	"mapb": {
		name: "mapb",
		description: "Display the previous 20 locations",
		callback: commandMapB,
	},
	"explore": {
		name: "explore",
		description: "Display location data by name or id",
		callback: commandExplore,
	},
	"catch": {
		name: "catch",
		description: "Attempt to catch a Pokemon",
		callback: commandCatch,
	},
	"inspect": {
		name: "inspect",
		description: "View stats of a caught Pokemon",
		callback: commandInspect,
	},
	"pokedex": {
		name: "pokedex",
		description: "View Pokemon currently in your pokedex",
		callback: commandPokedex,
	},
	}
}


func main() {
	

	scanner := bufio.NewScanner(os.Stdin)


	for ;; {
		fmt.Print("Pokedex > ")

		for scanner.Scan() {
			input := scanner.Text()
			cleaned := cleanInput(input)
			first := cleaned[0]
			if len(cleaned) > 1 {
				if first == "explore" {
					setIdSearch(cleaned[1])
				}
				if first == "catch" || first == "inspect" {
					setPokemon(cleaned[1])
				}
			}
			err := commands[first].callback()
			if err != nil {
				fmt.Println("Unknown command")
			}
				

			fmt.Print("Pokedex > ")
		}
	}
}
