package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Tanner-Denti/pokedexcli/internal/pokecache"
	"github.com/Tanner-Denti/pokedexcli/internal/types"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	cacheTimeout := 5 * time.Second
	cache := pokecache.NewCache(cacheTimeout)

	conf := types.Config{
		Cache:       cache,
		Pokedex: make(map[string]types.Pokemon),
		NextUrl:     LocationAreasEndpoint,
		PreviousUrl: "",
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := words[1:]

		command, exists := getCommands()[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(&conf, args...)
		if err != nil {
			fmt.Println(err)
			continue
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

type cliCommand struct {
	name        string
	description string
	callback    func(*types.Config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 areas on the map",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the last 20 areas on the map",
			callback:    commandMapb,
		},
		"explore": {
			name: "explore",
			description: "Displays Pokemon in the given area",
			callback: commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Attempt to catch a Pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Inspect a Pokemon if you have it",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "List all caught pokemon",
			callback: commandPokedex,
		},
	}
}
