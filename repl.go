package main

import "strings"

func cleanInput(text string) []string {
	s := strings.ToLower(text)
	str := strings.Fields(s)
	return str
}
