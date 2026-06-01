package main 

import (
	"fmt"
	"encoding/json"
	"net/http"
	"math/rand"
)

type experience struct {
	BaseExperience int `json:"base_experience"`
}

func getURL(s string) string {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon")
	url += "/" + s 

	return url 
}

func DisplayChance(s string) bool {
	var abilty experience
	var catched bool
	path := getURL(s)
	var chance int
	var midlle int 
	midlle = abilty.BaseExperience / 2

	res, err := http.Get(path)
	if err != nil {
		panic("Couldn't Open")
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&abilty)
	if err != nil {
		panic("OOO")
	}

	chance = rand.Intn(abilty.BaseExperience)
	if chance >= midlle {

		fmt.Printf("Throwing a Pokeball at %v...\n", s)
		fmt.Printf("%v was caught!\n", s)
		fmt.Printf("IDK >")
		catched = true
		return catched
	}else {
		fmt.Printf("Throwing a Pokeball at %v...\n", s)
		fmt.Printf("%v escaped!\n", s)
		fmt.Printf("IDK >")
		catched = false
		return false
	}
}
