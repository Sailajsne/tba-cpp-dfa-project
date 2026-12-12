package main

// 1. dfaVariable: diawali huruf (a-z, A-Z) atau '_', diikuti 0 atau lebih huruf, digit (0-9), atau '_'
func dfaVariable(lex string) (string, bool) {
	if len(lex) == 0 {
		return "", false
	}
	state := 0 // q0: initial, q1: final, -1: q_dead

	for i := 0; i < len(lex); i++ {
		ch := lex[i]
		isLetterOrUnder := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
		isDigit := ch >= '0' && ch <= '9'

		switch state {
		case 0:
			if isLetterOrUnder {
				state = 1
			} else {
				return "", false
			}
		case 1:
			if isLetterOrUnder || isDigit {
				state = 1
			} else {
				return "", false
			}
		}
	}

	if state == 1 {
		return "VAR", true
	}
	return "", false
}

// 2. dfaInteger: satu atau lebih digit (0-9)
func dfaInteger(lex string) (string, bool) {
	if len(lex) == 0 {
		return "", false
	}
	state := 0 // q0: initial, q1: final

	for i := 0; i < len(lex); i++ {
		ch := lex[i]
		if ch >= '0' && ch <= '9' {
			state = 1
		} else {
			return "", false
		}
	}

	if state == 1 {
		return "INT_LIT", true
	}
	return "", false
}

// 3. dfaAssignOp: karakter tunggal "="
func dfaAssignOp(lex string) (string, bool) {
	state := 0 // q0: initial, q1: final
	for i := 0; i < len(lex); i++ {
		if state == 0 && lex[i] == '=' {
			state = 1
		} else {
			return "", false
		}
	}
	if state == 1 {
		return "ASSIGN", true
	}
	return "", false
}

// 4. dfaArithOp: karakter tunggal "+", "-", "*", atau "/"
func dfaArithOp(lex string) (string, bool) {
	state := 0 // q0: initial, q1: final
	for i := 0; i < len(lex); i++ {
		ch := lex[i]
		if state == 0 && (ch == '+' || ch == '-' || ch == '*' || ch == '/') {
			state = 1
		} else {
			return "", false
		}
	}
	if state == 1 {
		return "ARITH_OP", true
	}
	return "", false
}

// 5. dfaDelimiter: karakter tunggal "(", ")", atau ";"
func dfaDelimiter(lex string) (string, bool) {
	state := 0 // q0: initial, q1: LPAREN, q2: RPAREN, q3: SEMI
	for i := 0; i < len(lex); i++ {
		if state != 0 {
			return "", false
		}
		switch lex[i] {
		case '(':
			state = 1
		case ')':
			state = 2
		case ';':
			state = 3
		default:
			return "", false
		}
	}

	switch state {
	case 1:
		return "LPAREN", true
	case 2:
		return "RPAREN", true
	case 3:
		return "SEMI", true
	default:
		return "", false
	}
}

// MultiDFA mengevaluasi satu lexeme sesuai urutan prioritas 1 s.d. 5
func MultiDFA(lex string) (string, bool) {
	if tok, ok := dfaVariable(lex); ok {
		return tok, true
	}
	if tok, ok := dfaInteger(lex); ok {
		return tok, true
	}
	if tok, ok := dfaAssignOp(lex); ok {
		return tok, true
	}
	if tok, ok := dfaArithOp(lex); ok {
		return tok, true
	}
	if tok, ok := dfaDelimiter(lex); ok {
		return tok, true
	}
	return "", false
}
