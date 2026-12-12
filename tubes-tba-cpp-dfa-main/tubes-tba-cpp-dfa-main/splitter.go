package main

import (
	"strings"
	"unicode"
)

// Split memecah string kode C++ menjadi slice lexeme ([]string)
func Split(input string) []string {
	var tokens []string
	var current strings.Builder

	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}

	for _, ch := range input {
		if unicode.IsSpace(ch) {
			flush()
			continue
		}

		// Operator tunggal & delimiter langsung dipisah sebagai token tersendiri
		switch ch {
		case '=', '+', '-', '*', '/', '(', ')', ';':
			flush()
			tokens = append(tokens, string(ch))
		default:
			current.WriteRune(ch)
		}
	}

	flush()
	return tokens
}
