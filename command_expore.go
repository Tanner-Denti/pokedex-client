package main

import (
	"github.com/Tanner-Denti/pokedexcli/internal/types"
	"github.com/Tanner-Denti/pokedexcli/internal/clients"
	"errors"
	"fmt"
)

func commandExplore(conf *types.Config, args ...string) error {
	if len(args) == 0 {
		return errors.New("please enter a city/area you would like to explore")
	}

	area := args[0]
	fmt.Printf("Exploring %v...\n", area)

	pokemon, err := clients.GetPokemonInLocationArea(conf, LocationAreaEndpoint, area)
	if err != nil {
		return err
	}
	
	fmt.Println("Found Pokemon:")
	for _, p := range pokemon {
		fmt.Printf(" - %v\n", p)
	}
	
	return nil
}