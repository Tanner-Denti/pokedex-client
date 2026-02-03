package main

import (
	"github.com/Tanner-Denti/pokedexcli/internal/types"
	"fmt"
)

func commandPokedex(conf *types.Config, args ...string) error {

	fmt.Println("Your Pokedex: ")

	for _, pokemon := range conf.Pokedex {
		fmt.Printf(" - %v\n", pokemon.Name)
	}
	
	return nil
}