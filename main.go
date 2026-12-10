package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <input.cpp> [grammar_cnf.txt]")
		os.Exit(2)
	}
	grammarPath := "grammar_cnf.txt"
	if len(os.Args) >= 3 {
		grammarPath = os.Args[2]
	}

	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	g, err := LoadGrammar(grammarPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Tahap 1: Split
	lexemes := Split(string(src))
	// Tahap 2: Multi-DFA
	tokens, ok := Tokenize(lexemes)
	if !ok {
		fmt.Println("Syntax Error")
		return
	}
	// Tahap 3: CYK
	if CYK(g, tokens) {
		fmt.Println("Accepted")
	} else {
		fmt.Println("Syntax Error")
	}
}
