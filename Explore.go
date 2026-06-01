package main 

import (
	"fmt"
	"encoding/json"
	"net/http"
)

type Results_Pokemon struct {
	Name string `json:"name"`
	URL string `json:"url"`
}

type names struct {
	Name string `json:"name"`
}

type pokemonType struct {
	Pokemon names `json:"pokemon"`
}
	
type Pokemons struct {
	Encounter string `json:"encounter_method_rates"`
	Pokemonencounter []pokemonType `json:"pokemon_encounters"`
}

func pokemonArea(area string) string {
	path := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/")
	path += area
	
	return path
}


func jsonEncoding(area string) {
	var pokemons Pokemons
	path := pokemonArea(area)
	res, err := http.Get(path)
	if err != nil {
		panic("COULDN'T OPEN URL")
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	decoder.Decode(&pokemons)

	for _, val := range pokemons.Pokemonencounter {
		fmt.Printf("%v value", val.Pokemon.Name)

	}
}

