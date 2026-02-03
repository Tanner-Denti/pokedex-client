package clients

import (
	"github.com/Tanner-Denti/pokedexcli/internal/types"
	"net/http"
	"encoding/json"
	"errors"
	"io"
)

func GetNextLocationAreas(conf *types.Config) ([]string, error) {
	if conf.NextUrl == "" {
		return []string{}, errors.New("you're on the last page")
	}

	return getLocationAreas(conf.NextUrl, conf)
}

func GetPrevLocationAreas(conf *types.Config) ([]string, error) {
	if conf.PreviousUrl == "" {
		return []string{}, errors.New("you're on the first page")
	}

	return getLocationAreas(conf.PreviousUrl, conf)
}

func getLocationAreas(url string, conf *types.Config) ([]string, error) {
	var rawData []byte

	if val, ok := conf.Cache.Get(url); ok {
		rawData = val
	} else {
		res, err := http.Get(url)
		if err != nil {
			return []string{}, err
		}
		defer res.Body.Close()
	
		rawData, err = io.ReadAll(res.Body)
		if err != nil {
			return []string{}, err
		}

		conf.Cache.Add(url, rawData)
	}
	
	locAreas := types.LocationAreas{}
	err := json.Unmarshal(rawData, &locAreas)
	if err != nil {
		return []string{}, err
	}

	conf.NextUrl = locAreas.NextUrl
	conf.PreviousUrl = locAreas.PrevUrl
	
	areas := []string{}
	for _, area := range locAreas.LocationAreas {
		areas = append(areas, area.Name)
	}

	return areas, nil
}

func GetPokemonInLocationArea(conf *types.Config, url, locationArea string) ([]string, error) {
	endpoint := url + locationArea

	var rawData []byte
	if val, ok := conf.Cache.Get(endpoint); ok {
		rawData = val
	} else {
		res, err := http.Get(endpoint)
		if err != nil {
			return []string{}, err
		}
		defer res.Body.Close()
		
		rawData, err = io.ReadAll(res.Body) 
		if err != nil {
			return []string{}, err
		}

		conf.Cache.Add(endpoint, rawData)
	}

	var locationAreaDetail types.LocationAreaDetail
	err := json.Unmarshal(rawData, &locationAreaDetail)
	if err != nil {
		return []string{}, err
	}

	pokemonSlice := []string{}
	for _, pe := range locationAreaDetail.PokemonEncounters {
		pokemonSlice = append(pokemonSlice, pe.Pokemon.Name)
	}

	return pokemonSlice, nil
}

func GetPokemon(conf *types.Config, url, pokemonStr string) (types.Pokemon, error) {
	endpoint := url + pokemonStr

	var rawData []byte
	if val, ok := conf.Cache.Get(endpoint); ok {
		rawData = val
	} else {
		res, err := http.Get(endpoint)
		if err != nil {
			return types.Pokemon{}, err
		}
		defer res.Body.Close()

		rawData, err = io.ReadAll(res.Body)
		if err != nil {
			return types.Pokemon{}, err
		}

		conf.Cache.Add(endpoint, rawData)
	}

	var pokemon types.Pokemon
	err := json.Unmarshal(rawData, &pokemon)
	if err != nil {
		return types.Pokemon{}, err
	}

	return pokemon, nil
}