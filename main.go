package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	cache "github.com/Eutychus-Kimutai/pokedexcli/internal"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var Cmds map[string]cliCommand
var locs string
var cacheInit *cache.Cache

func init() {
	cacheInit = cache.NewCache(10 * time.Second)

}

func mapFunc() {
	res, err := http.Get(url)
	if err != nil {
		fmt.Println("error getting results: ", err)
	}
	defer res.Body.Close()
	var data map[string]interface{}
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&data); err != nil {
		log.Fatal(err)
	}
	results, ok := data["results"].([]interface{})
	if !ok {
		fmt.Println("error getting results")
	}

	for i := 0; i < len(results); i++ {
		name, ok := results[i].(map[string]interface{})
		if !ok {
			fmt.Println("error getting results map")
		}
		locs = name["name"].(string)

		fmt.Println(name["name"])
	}
	val := []byte(locs)
	cacheInit.Add(url, val)
}

func mapbFunc() {
	fmt.Println(cacheInit.Get(url))

}

var secondWord string

func main() {
	generateR()
	Cmds = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback: func() error {
				fmt.Println("Closing the Pokedex... Goodbye!")
				return nil
			},
		},
		"help": {
			name:        "help",
			description: "Welcome to pokedex",
			callback: func() error {
				helpCmd()
				return nil
			},
		},
		"map": {
			name:        "map",
			description: "Displays names of 20 location areas",
			callback: func() error {
				mapFunc()
				return nil
			},
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous locations",
			callback: func() error {
				mapbFunc()
				return nil
			},
		},
		//Add explore command
		"explore": {
			name:        "explore",
			description: "Shows lists all the pokemon located in a chosen area",
			callback: func() error {
				exploreFunc(secondWord)
				return nil
			},
		},
		"catch": {
			name:        "catch",
			description: "shows nammes of pokemon caught",
			callback: func() error {
				catchFunc(secondWord)
				return nil
			},
		},
		"inspect": {
			name:        "inspect",
			description: "show caught pokemon",
			callback: func() error {
				inspectFunc(secondWord)
				return nil
			},
		},
		"pokedex": {
			name:        "pokedex",
			description: "Show all the pokemons caught",
			callback: func() error {
				pokedexFunc()
				return nil
			},
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	word := []string{}
	for i := 0; ; i++ {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			word = cleanInput(scanner.Text())
			if len(word) > 1 {
				secondWord = word[1]
			}
			if len(word) == 0 {
				fmt.Println("No word provided")
				os.Exit(0)
			}
		}
		_, ok := Cmds[word[0]]
		if !ok {
			fmt.Println("Unknown command")
			os.Exit(0)
		}
		Cmds[word[0]].callback()
		if word[0] == "exit" {
			os.Exit(0)
		}
	}
}
