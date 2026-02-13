package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func exploreFunc(u string) {
	locUrl := url + "/" + u
	res, err := http.Get(locUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	fmt.Printf("Exploring %v...\nFound Pokemon:\n", u)
	var raw map[string]interface{}
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&raw); err != nil {
		log.Fatal(err)
	}
	e, ok := raw["pokemon_encounters"].([]interface{})
	if !ok {
		fmt.Println("error getting encounters map")
	}
	encounters := []string{}
	for i := 0; i < len(e); i++ {
		v, ok := e[i].(map[string]interface{})
		if !ok {
			fmt.Println("error at encounter type assertion")
		}

		c, _ := v["pokemon"].(map[string]interface{})
		d, _ := c["name"].(string)

		fmt.Printf("- %v\n", d)
		encounters = append(encounters, d)
	}
}
