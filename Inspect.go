package main

import (
	"fmt"
	"encoding/json"
	"net/http"
)

type inspect struct {
	Name string `json:"name"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []stat `json:"stats"`
	Types []shit `json:"types"`
}

type type_ struct {
	NameType string `json:"name"`
}

type shit struct {
	Type_1 type_ `json:"type"`
}

type stat struct {
	Amount int `json:"base_stat"`
	Stat statNameURL `json:"stat"`
}

type statNameURL struct {
	NameStat string `json:"name"`
}	

func getURLI(s string) string {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon")
	url += "/" + s 

	return url 
}

func Fetch[T any](url string) T {
	var result T

	req, err := http.Get(url)
	if err != nil {
		panic("COULDNT OPEN URL")
	}
	defer req.Body.Close()

	decoder := json.NewDecoder(req.Body)
	err = decoder.Decode(&result)
	if err != nil {
		fmt.Printf("%T", result)
		
	}

	return result
}

func DisplayINFO(pokemon_name string) {
	var ins inspect 
	url := getURLI(pokemon_name)

	ins = Fetch[inspect](url)

	fmt.Printf("Name: %v\n", ins.Name)
	fmt.Printf("Height: %v\n", ins.Height)
	fmt.Printf("Weight: %v\n", ins.Weight)

	fmt.Printf("Stats :\n")
	for _, stat := range ins.Stats {
		fmt.Printf("  -%v: %v\n", stat.Stat.NameStat, stat.Amount)
	}

	fmt.Printf("Types :\n")
	for _, type_shit := range ins.Types {
		fmt.Printf("  - %v\n", type_shit.Type_1.NameType)
	}
	
}
