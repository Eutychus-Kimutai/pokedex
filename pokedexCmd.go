package main

import "fmt"

func pokedexFunc() {
	fmt.Printf("Your Pokedex:\n")
	for i := 0; i < len(Pokemon); i++ {
		x := Pokemon[i]
		fmt.Printf("- %v\n", x.Name)
	}
}
