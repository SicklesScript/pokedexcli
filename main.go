package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/sicklesscript/pokedexcli/internal/pokecache"
)

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Prints the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Prints the previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Prints a list of the pokemon in area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Throw a Pokeball at a Pokemon to try and catch it",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "View information of caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "View caught Pokemon",
			callback:    commandPokedex,
		},
	}
}

func main() {

	con := config{
		cache:   pokecache.NewCache(5 * time.Minute),
		Pokedex: make(map[string]pokemonData),
	}

	rand.Seed(time.Now().UnixNano())
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		cleanedInput := cleanInput(scanner.Text())
		if len(cleanedInput) != 0 {
			command := cleanedInput[0]
			con.Args = cleanedInput
			if com, ok := getCommands()[command]; !ok {
				fmt.Println("Unknown command")
				continue
			} else {
				err := com.callback(&con)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					continue
				}
			}

		}
	}
}
