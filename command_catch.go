package main

import (
	"github.com/Tanner-Denti/pokedexcli/internal/clients"
	"github.com/Tanner-Denti/pokedexcli/internal/types"
	"errors"
	"math/rand"
	"fmt"
)


func commandCatch(conf *types.Config, args ...string) error {
	pokemonStr := args[0]

	pokemon, err := clients.GetPokemon(conf, PokemonEndpoint, pokemonStr)
	if err != nil {
		return errors.New("could not find pokemon")
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemon.Name)

	successProbabilityThreshold := (100.0 - (float64(pokemon.Experience) / 3.0)) / 100.0
	if successProbabilityThreshold < 0.05 {
		successProbabilityThreshold = 0.05
	}

	catch := false
	pokeballChance := rand.Float64()
	if pokeballChance <= successProbabilityThreshold {
		catch = true
	}

	if catch {
		fmt.Printf("%v was caught!\n", pokemon.Name)
		conf.Pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%v escaped!\n", pokemon.Name)
	}

	return nil
}