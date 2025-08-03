package main

import (
	"strings"
)

func cleanInput(text string) []string {
	if text == "" {
		return []string{}
	}

	trimmed := strings.Trim(text, " ")

	tokens := strings.Fields(trimmed)

	for i, token := range tokens {
		tokens[i] = strings.ToLower(token)
	}

	return tokens
}
