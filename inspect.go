package main

import (
	"fmt"
)

func inspectFunc(name string) {
	var found = false
	for i := 0; i < len(Pokemon); i++ {
		x := Pokemon[i]
		if x.Name == name {
			fmt.Printf("Name: %v\n", name)
			fmt.Printf("Height: %v\n", x.Height)
			fmt.Printf("Weight: %v\n", x.Weight)
			fmt.Printf("Stats: %v\n", x.Stats)
			fmt.Printf("Types: %v\n", x.Type)
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("%v not caught...\n", name)

	}

}
