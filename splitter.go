package main

// Split memecah source code menjadi lexeme (Tahap 1).
func Split(src string) []string {
	var out []string
	var buf []rune

	flush := func() {
		if len(buf) > 0 {
			out = append(out, string(buf))
			buf = buf[:0]
		}
	}

	rs := []rune(src)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			flush()
		case c == '(' || c == ')' || c == '{' || c == '}' ||
			c == ',' || c == ';' || c == '+' || c == '-' ||
			c == '*' || c == '/':
			flush()
			out = append(out, string(c))
		case c == '=' || c == '!' || c == '<' || c == '>':
			flush()
			if i+1 < len(rs) && rs[i+1] == '=' {
				out = append(out, string([]rune{c, '='}))
				i++
			} else {
				out = append(out, string(c)) // "!" tunggal akan ditolak DFA
			}
		default:
			buf = append(buf, c)
		}
	}
	flush()
	return out
}
