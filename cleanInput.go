package main

import (
	"strings"
)

func cleanInput(text string) []string {
    var words []string
    word := ""

    for _, char := range text {
        if char == ' ' {
		if word != "" {

			words = append(words, word)
			word = ""
		}

		continue
        }
	
	word += string(char) 

    }
    if word != "" {
	    words = append(words, word)
	}
	
    for index, word :=  range words {
	    words[index] = strings.ToLower(word)
    }

    return words
}
