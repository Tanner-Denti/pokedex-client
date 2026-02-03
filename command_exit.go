package main

import (
	"fmt"
	"os"
	"github.com/Tanner-Denti/pokedexcli/internal/types"
)

func commandExit(conf *types.Config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}