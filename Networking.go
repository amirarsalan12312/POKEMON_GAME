package main

import (
	"net/http"
	"fmt"
	"encoding/json"
	"io"
)

type LocationArea struct {
	Name string `json:"name"`
	URL string `json:"url"`
}

type paths struct{
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []LocationArea `json:"results"`
}

func NextURL(Url paths, cacheObj *Cache) paths {
	var urls paths

	if entry, ok := cacheObj.URLS[Url.Next]; ok == true {

		bodyBytes := entry.val
		err := json.Unmarshal(bodyBytes, &urls)

		if err != nil {
			panic("OH MY GOD")
		}

	}else {
		res, err := http.Get(Url.Next)
		if err != nil {
			fmt.Printf("ERROR WHILE LOADING !!!")
		}
		defer res.Body.Close()
		bodyBytes, err := io.ReadAll(res.Body)

		if err != nil {
			panic("OH NO")
		}
		json.Unmarshal(bodyBytes, &urls)

		cacheObj.Add(Url.Next, bodyBytes)

	}

	
	return urls

}
func DisplayNames(Url paths)  {
	for _, url := range Url.Results {
		fmt.Printf("%v\n", url.Name)
	}
	fmt.Printf("IDK >")

}

func PreviousURL(Url paths, cacheObj *Cache) paths {
	var urls paths

	if entry, ok := cacheObj.URLS[Url.Previous]; ok == true {
		fmt.Println("WE USED IT")
		bodyBytes := entry.val
		json.Unmarshal(bodyBytes, &urls)

	}else {
		res, err := http.Get(Url.Previous)
		if err != nil {
			fmt.Printf("ERROR WHILE LOADING !!!")
		}
		defer res.Body.Close()

		bodyBytes, err := io.ReadAll(res.Body)

		if err != nil {
			panic("OH NO")
		}
		cacheObj.Add(Url.Previous, bodyBytes)

		json.Unmarshal(bodyBytes, &urls)
	}




	return urls

}

func Pokemon() (paths, *Cache) {
	
	var urls paths
	res, err := http.Get("https://pokeapi.co/api/v2/location-area")
	if err != nil {
		fmt.Printf("ERROR WHILE LOADING !!!")
	}
	defer res.Body.Close()
	bodyBytes, err := io.ReadAll(res.Body)

	if err != nil {
		panic("OH NO")
	}

	newCacheObj := NewCache()
	newCacheObj.Add("https://pokeapi.co/api/v2/location-area", bodyBytes)

	json.Unmarshal(bodyBytes, &urls)

	return urls, newCacheObj
}
