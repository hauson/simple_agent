package edit

import "strings"

// stripTrailingWhitespace removes trailing whitespace from each line while preserving line endings.
// It matches claude-code's behavior and treats CRLF/LF/CR.
func stripTrailingWhitespace(s string) string {
	parts := splitWithDelimiters(s)
	var b strings.Builder
	b.Grow(len(s))
	for i, p := range parts {
		if i%2 == 0 {
			b.WriteString(strings.TrimRight(p, " \t"))
		} else {
			b.WriteString(p)
		}
	}
	return b.String()
}

// splitWithDelimiters splits on line endings and keeps the delimiters as separate items:
// [line, eol, line, eol, ...].
func splitWithDelimiters(s string) []string {
	if s == "" {
		return []string{""}
	}
	out := make([]string, 0, 16)
	start := 0
	for i := 0; i < len(s); {
		switch s[i] {
		case '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				out = append(out, s[start:i], "\r\n")
				i += 2
				start = i
				continue
			}
			out = append(out, s[start:i], "\r")
			i++
			start = i
		case '\n':
			out = append(out, s[start:i], "\n")
			i++
			start = i
		default:
			i++
		}
	}
	out = append(out, s[start:])
	return out
}

