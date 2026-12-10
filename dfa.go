package main

// Semua DFA dibuat manual dengan fungsi transisi state eksplisit (tanpa regexp).
// State -1 = dead state (Reject).

const dead = -1

// runDFA menjalankan DFA: start di state 0, mengembalikan state akhir.
func runDFA(s string, delta func(state int, r rune) int) int {
	state := 0
	for _, r := range s {
		state = delta(state, r)
		if state == dead {
			return dead
		}
	}
	return state
}

func isLetter(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }
func isDigit(r rune) bool  { return r >= '0' && r <= '9' }

// ---------- 1. dfaKeyword (trie, tabel transisi eksplisit) ----------

var kwDelta = map[int]map[rune]int{}
var kwAccept = map[int]string{}

func init() {
	words := map[string]string{
		"int": "KW_INT", "if": "KW_IF", "else": "KW_ELSE",
		"while": "KW_WHILE", "return": "KW_RETURN",
	}
	next := 1
	kwDelta[0] = map[rune]int{}
	for w, tok := range words {
		cur := 0
		for _, r := range w {
			nxt, ok := kwDelta[cur][r]
			if !ok {
				nxt = next
				next++
				kwDelta[cur][r] = nxt
				kwDelta[nxt] = map[rune]int{}
			}
			cur = nxt
		}
		kwAccept[cur] = tok
	}
}

func dfaKeyword(s string) (string, bool) {
	st := runDFA(s, func(state int, r rune) int {
		if n, ok := kwDelta[state][r]; ok {
			return n
		}
		return dead
	})
	if st == dead {
		return "", false
	}
	tok, ok := kwAccept[st]
	return tok, ok
}

// ---------- 2. dfaIdentifier ----------
// q0 --(huruf|_)--> q1 ; q1 --(huruf|digit|_)--> q1 ; accept = {q1}

func dfaIdentifier(s string) bool {
	st := runDFA(s, func(state int, r rune) int {
		switch state {
		case 0:
			if isLetter(r) || r == '_' {
				return 1
			}
		case 1:
			if isLetter(r) || isDigit(r) || r == '_' {
				return 1
			}
		}
		return dead
	})
	return st == 1
}

// ---------- 3. dfaInteger ----------
// q0 --digit--> q1 ; q1 --digit--> q1 ; accept = {q1}

func dfaInteger(s string) bool {
	st := runDFA(s, func(state int, r rune) int {
		if (state == 0 || state == 1) && isDigit(r) {
			return 1
		}
		return dead
	})
	return st == 1
}

// ---------- 4. dfaAssignOp ----------

func dfaAssignOp(s string) bool {
	st := runDFA(s, func(state int, r rune) int {
		if state == 0 && r == '=' {
			return 1
		}
		return dead
	})
	return st == 1
}

// ---------- 5. dfaRelOp ----------
// q0: '='->q1, '!'->q3, '<'->q4, '>'->q5
// q1,q3: '='->q2 ; q4,q5: '='->q2 ; accept = {q2,q4,q5}
// ("=" tunggal di q1 dan "!" tunggal di q3 bukan accept)

func dfaRelOp(s string) bool {
	st := runDFA(s, func(state int, r rune) int {
		switch state {
		case 0:
			switch r {
			case '=':
				return 1
			case '!':
				return 3
			case '<':
				return 4
			case '>':
				return 5
			}
		case 1, 3, 4, 5:
			if r == '=' {
				return 2
			}
		}
		return dead
	})
	return st == 2 || st == 4 || st == 5
}

// ---------- 6. dfaArithOp ----------

func dfaArithOp(s string) bool {
	st := runDFA(s, func(state int, r rune) int {
		if state == 0 && (r == '+' || r == '-' || r == '*' || r == '/') {
			return 1
		}
		return dead
	})
	return st == 1
}

// ---------- 7. dfaDelimiter ----------

func dfaDelimiter(s string) (string, bool) {
	names := map[rune]string{
		'(': "LPAREN", ')': "RPAREN", '{': "LBRACE",
		'}': "RBRACE", ',': "COMMA", ';': "SEMI",
	}
	var tok string
	st := runDFA(s, func(state int, r rune) int {
		if state == 0 {
			if n, ok := names[r]; ok {
				tok = n
				return 1
			}
		}
		return dead
	})
	return tok, st == 1
}

// ---------- Multi-DFA: klasifikasi berurutan sesuai prioritas ----------

func Classify(lexeme string) (string, bool) {
	if tok, ok := dfaKeyword(lexeme); ok {
		return tok, true
	}
	if dfaIdentifier(lexeme) {
		return "ID", true
	}
	if dfaInteger(lexeme) {
		return "INT_LIT", true
	}
	if dfaAssignOp(lexeme) {
		return "ASSIGN", true
	}
	if dfaRelOp(lexeme) {
		return "REL_OP", true
	}
	if dfaArithOp(lexeme) {
		return "ARITH_OP", true
	}
	if tok, ok := dfaDelimiter(lexeme); ok {
		return tok, true
	}
	return "", false
}

// Tokenize mengubah []lexeme menjadi []token; ok=false jika ada lexeme tak dikenal.
func Tokenize(lexemes []string) ([]string, bool) {
	toks := make([]string, 0, len(lexemes))
	for _, lx := range lexemes {
		t, ok := Classify(lx)
		if !ok {
			return nil, false
		}
		toks = append(toks, t)
	}
	return toks, true
}
