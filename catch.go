package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Poke struct {
	Name   string
	Height float64
	Weight float64
	Stats  map[string]float64
	Type   []string
}

var Pokemon []Poke

func catchFunc(name string) {
	if name == "" {
		fmt.Println("error no name provided")
	}
	baseUrl := nameUrl + name
	fmt.Printf("Throwing a Pokeball at %v...\n", name)
	res, err := http.Get(baseUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	var data map[string]interface{}
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&data); err != nil {
		log.Fatal(err)
	}
	xp, ok := data["base_experience"].(float64)
	if !ok {
		fmt.Println("error asserting results")
	}
	w, ok := data["weight"].(float64)
	if !ok {
		fmt.Println("error getting weight")
	}
	h, ok := data["height"].(float64)
	if !ok {
		fmt.Println("error getting height")
	}
	s, ok := data["stats"].([]interface{})
	if !ok {
		fmt.Println("error getting stats")
	}
	stats := map[string]float64{}
	for i := 0; i < len(s); i++ {
		v, ok := s[i].(map[string]interface{})
		if !ok {
			fmt.Println("error getting individaul stat")
		}
		x, ok := v["stat"].(map[string]interface{})
		stats[x["name"].(string)] = v["base_stat"].(float64)
	}
	typeSlice := []string{}
	t, ok := data["types"].([]interface{})
	if !ok {
		fmt.Println("error getting types")
	}
	for i := 0; i < len(t); i++ {
		ty, ok := t[i].(map[string]interface{})
		if !ok {
			fmt.Println("error getting types")
		}
		y, ok := ty["type"].(map[string]interface{})
		typeSlice = append(typeSlice, y["name"].(string))
	}
	p := PFunc(xp)
	r := generateR()
	if r < p {
		Pokemon = append(Pokemon, Poke{
			Name:   name,
			Height: h,
			Weight: w,
			Stats:  stats,
			Type:   typeSlice,
		})
		fmt.Printf("Caught %v\n", name)
	} else {
		fmt.Printf("%v not caught", name)
	}
	fmt.Println(Pokemon)
}
