package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <path/to/input.cpp>")
		os.Exit(1)
	}

	filePath := os.Args[1]
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error membaca file: %v\n", err)
		os.Exit(1)
	}

	lexemes := Split(string(content))
	if len(lexemes) == 0 {
		fmt.Println("Syntax Error")
		return
	}

	var tokens []string
	for _, lex := range lexemes {
		tok, ok := MultiDFA(lex)
		if !ok {
			fmt.Println("Syntax Error")
			return
		}
		tokens = append(tokens, tok)
	}

	fmt.Printf("[%s]\n", strings.Join(tokens, ", "))
}
