package main

import (
	"fmt"
	"github.com/Tanner-Denti/pokedexcli/internal/clients"
	"github.com/Tanner-Denti/pokedexcli/internal/types"
)

func commandMap(conf *types.Config, args ...string) error {
	// get a list of location-area names
	locationAreas, err := clients.GetNextLocationAreas(conf)
	if err != nil {
		return err
	}
	
	for _, loca := range locationAreas {
		fmt.Println(loca)
	}
	
	return nil
}