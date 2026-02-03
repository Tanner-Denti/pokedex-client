package types

import (
	"github.com/Tanner-Denti/pokedexcli/internal/pokecache"
)

type LocationAreas struct {
	Count int `json:"count"`
	NextUrl string `json:"next"` 
	PrevUrl string `json:"previous"`
	LocationAreas []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	Url string `json:"url"`
}

type LocationAreaDetail struct {
	Name string `json:"name"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
		Url string `json:"url"` 
	}
}

type Pokemon struct {
	Name string `json:"name"`
	Experience int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct {
		Points int `json:"base_stat"`
		Stat struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	}
}

type Config struct {
	Cache *pokecache.Cache
	Pokedex map[string]Pokemon
	NextUrl string
	PreviousUrl string
}