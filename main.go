package main 

import (
	"fmt"
	"os"
	"bufio"
	
)


type cliCommand struct {
	name string
	description string
	callback func() error
}

func commandExit() error {
	fmt.Printf("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Printf(`Welcome to the Pokedex!
	Usage:

	help: Displays a help message
	exit: Exit the Pokedex
	`)
	return nil
}

func commandDisplay() error {
	fmt.Printf("DISPLAYING\n")
	return nil
}


func main() {
	scanner := bufio.NewScanner(os.Stdin)
	catchedPokemons := make(map[string]bool)
	commands := map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the IDK",
			callback: commandExit,
		},
		"help": {
			name: "help",
description: "ITS FUCKING HELP",
			callback: commandHelp,

		},
		"map": {
			name: "map",
			description: "Displays the map",
			callback: commandDisplay,
		},
		"mapb": {
			name: "mapb",
			description: "Displays the map",
			callback: commandDisplay,
		},
		"explore": {
			name: "explore",
			description: "explore pocemons!!!!!!!!!!!!",
			callback: commandDisplay,
		},
		"catch": {
			name: "catch",
			description: "catch pocemons!!!!!!!!!!!!",
			callback: commandDisplay,
		},
		"inspect": {
			name: "inspect",
			description: "inspect the pokemons",
			callback: commandDisplay,
		},
		"pokedex": {
			name: "pokedex",
			description: "pokedex list",
			callback: commandDisplay,
		},
	}


	fmt.Printf("IDK > ")
	paths, pointer_Cache := Pokemon()
	for scanner.Scan() {

		var area string

		var pokemon_name string
		var pokemon_inspect string

		user_input := scanner.Text()
		strings := cleanInput(user_input)

		if len(strings) == 2 {
			if strings[0] == "explore" {
				area = strings[1]
				user_input = "explore"
			}else if strings[0] == "catch" {
				pokemon_name = strings[1]
				user_input = "catch"
			}else if strings[0] == "inspect" {
				pokemon_inspect = strings[1]
				user_input = "inspect"
			}else {
				panic("OH NOOO")
			}
		}




		if command, ok := commands[user_input]; ok != true {
			fmt.Printf("\nIDK > ")
			fmt.Printf("\nUknown command")

		} else {
			if command.name == "exit" {
				command.callback()
			}else if command.name == "help" {
				command.callback()

			}else if command.name == "map" {
				DisplayNames(paths)
				paths  = NextURL(paths, pointer_Cache)
			}else if command.name == "mapb" {
				paths = PreviousURL(paths, pointer_Cache)
				DisplayNames(paths)

			}else if command.name == "explore" {
				fmt.Printf("we are in ")
				jsonEncoding(area)
			
			}else if command.name == "catch" {
				catched := DisplayChance(pokemon_name)
				if catched {
					catchedPokemons[pokemon_name] = true
				}

			}else if command.name == "inspect" {
				if _, ok := catchedPokemons[pokemon_inspect]; ok == true {
					DisplayINFO(pokemon_inspect)
					fmt.Printf("\nIDK >")
				}else {
					fmt.Printf("CANT DO THAT")
				}

			}else if command.name == "pokedex" {
				fmt.Printf("Your Pokedex:\n")
				for item, _ := range catchedPokemons {
					fmt.Printf("- %v\n", item)
				}

				fmt.Printf("\nIDK >")
				
			}
			
			
		}

	}

}
