package main

import (
	"fmt"
	"github.com/Tanner-Denti/pokedexcli/internal/types"
)

func commandHelp(conf *types.Config, args ...string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for name, command := range getCommands() {
		fmt.Printf("%v: %v\n", name, command.description)
	}
	return nil
}
