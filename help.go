package main

import "fmt"

func helpCmd() {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, v := range Cmds {
		n := v.name
		u := v.description
		fmt.Printf("%v: %v\n", n, u)
	}

}
