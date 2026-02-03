package main

import (
	"errors"
	"github.com/Tanner-Denti/pokedexcli/internal/types"
	"fmt"
)

func commandInspect(conf *types.Config, args ...string) error {
	
	pokemonStr := args[0]
	if pokemonStr == "" {
		return errors.New("supply a pokemon name")
	}

	pokemon, ok := conf.Pokedex[pokemonStr]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Println("Stats: ")
	for _, s := range pokemon.Stats {
		fmt.Printf("  -%v: %v\n", s.Stat.Name, s.Points)
	}
	fmt.Println("Types: ")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %v\n", t.Type.Name)
	}

	return nil
}