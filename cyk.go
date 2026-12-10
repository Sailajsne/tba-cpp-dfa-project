package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Grammar struct {
	Start    string
	Terminal map[string][]string  // terminal -> daftar LHS (A -> a)
	Binary   map[[2]string][]string // (B,C) -> daftar LHS (A -> B C)
}

// LoadGrammar membaca grammar_cnf.txt.
func LoadGrammar(path string) (*Grammar, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	g := &Grammar{
		Terminal: map[string][]string{},
		Binary:   map[[2]string][]string{},
	}
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "->", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("baris %d: format salah", lineNo)
		}
		lhs := strings.TrimSpace(parts[0])
		rhs := strings.Fields(parts[1])
		if g.Start == "" {
			g.Start = lhs // LHS aturan pertama = start symbol
		}
		switch len(rhs) {
		case 1:
			g.Terminal[rhs[0]] = append(g.Terminal[rhs[0]], lhs)
		case 2:
			k := [2]string{rhs[0], rhs[1]}
			g.Binary[k] = append(g.Binary[k], lhs)
		default:
			return nil, fmt.Errorf("baris %d: bukan bentuk CNF", lineNo)
		}
	}
	return g, sc.Err()
}

// CYK mengembalikan true jika token dapat diturunkan dari start symbol.
func CYK(g *Grammar, tokens []string) bool {
	n := len(tokens)
	if n == 0 {
		return false
	}
	// table[i][l] = himpunan non-terminal yang menurunkan tokens[i : i+l]
	table := make([][]map[string]bool, n)
	for i := range table {
		table[i] = make([]map[string]bool, n+1)
	}

	for i, t := range tokens {
		cell := map[string]bool{}
		for _, a := range g.Terminal[t] {
			cell[a] = true
		}
		table[i][1] = cell
	}

	for l := 2; l <= n; l++ {
		for i := 0; i+l <= n; i++ {
			cell := map[string]bool{}
			for k := 1; k < l; k++ {
				left, right := table[i][k], table[i+k][l-k]
				for b := range left {
					for c := range right {
						for _, a := range g.Binary[[2]string{b, c}] {
							cell[a] = true
						}
					}
				}
			}
			table[i][l] = cell
		}
	}
	return table[0][n][g.Start]
}
