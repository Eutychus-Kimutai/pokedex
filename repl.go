package main

import "strings"

func cleanInput(text string) []string {
	txt := []string{}
	str := strings.Fields(text)
	for _, s := range str {
		txt = append(txt, strings.ToLower(s))
	}
	return txt
}
