package skilltool

import (
	"errors"
	"strconv"
	"strings"
)

// SubstituteArguments replaces Claude Code style placeholders:
// - $ARGUMENTS
// - $ARGUMENTS[0], $ARGUMENTS[1], ...
// - $0, $1, ... (shorthand)
// - named args ($foo) when argumentNames are provided
//
// If appendIfNoPlaceholder is true and args is non-empty, appends "\n\nARGUMENTS: {args}"
// when no placeholders were found.
func SubstituteArguments(content string, args string, appendIfNoPlaceholder bool, argumentNames []string) (string, error) {
	// args is explicitly provided (can be empty string) in this function signature.
	original := content

	parsed, err := parseShellLikeArgs(args)
	if err != nil {
		return "", err
	}

	// Named arguments: $foo, $bar...
	for i := 0; i < len(argumentNames); i++ {
		name := strings.TrimSpace(argumentNames[i])
		if name == "" {
			continue
		}
		repl := ""
		if i < len(parsed) {
			repl = parsed[i]
		}
		content = replaceNamedVar(content, name, repl)
	}

	// $ARGUMENTS[index]
	content = replaceIndexedArguments(content, parsed)

	// $0 / $1 shorthand (not followed by word-char)
	content = replaceDollarNumber(content, parsed)

	// $ARGUMENTS full string
	content = strings.ReplaceAll(content, "$ARGUMENTS", args)

	if content == original && appendIfNoPlaceholder && strings.TrimSpace(args) != "" {
		content = content + "\n\nARGUMENTS: " + args
	}
	return content, nil
}

func parseShellLikeArgs(s string) ([]string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}

	var out []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false

	flush := func() {
		if cur.Len() == 0 {
			return
		}
		out = append(out, cur.String())
		cur.Reset()
	}

	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
				continue
			}
			cur.WriteByte(ch)
			continue
		}
		if inDouble {
			switch ch {
			case '"':
				inDouble = false
			case '\\':
				escaped = true
			default:
				cur.WriteByte(ch)
			}
			continue
		}

		switch ch {
		case ' ', '\t', '\n':
			flush()
		case '\\':
			escaped = true
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		default:
			cur.WriteByte(ch)
		}
	}

	if escaped || inSingle || inDouble {
		return nil, errors.New("invalid args quoting (unclosed quote or trailing escape)")
	}
	flush()
	return out, nil
}

func replaceNamedVar(content, name, replacement string) string {
	pat := "$" + name
	var b strings.Builder
	pos := 0
	for {
		idx := strings.Index(content[pos:], pat)
		if idx == -1 {
			b.WriteString(content[pos:])
			return b.String()
		}
		idx += pos
		end := idx + len(pat)

		// Check next char isn't '[' or word char.
		if end < len(content) {
			next := content[end]
			if next == '[' || isWordChar(next) {
				// Skip: treat as literal match.
				b.WriteString(content[pos:end])
				pos = end
				continue
			}
		}

		b.WriteString(content[pos:idx])
		b.WriteString(replacement)
		pos = end
	}
}

func replaceIndexedArguments(content string, args []string) string {
	const prefix = "$ARGUMENTS["
	var b strings.Builder
	for i := 0; i < len(content); {
		j := strings.Index(content[i:], prefix)
		if j == -1 {
			b.WriteString(content[i:])
			return b.String()
		}
		j += i
		b.WriteString(content[i:j])
		k := j + len(prefix)
		// parse digits until ']'
		n := 0
		start := k
		for k < len(content) && content[k] >= '0' && content[k] <= '9' {
			n = n*10 + int(content[k]-'0')
			k++
		}
		if k >= len(content) || content[k] != ']' || k == start {
			// Not a well-formed index; write literal '$' and continue.
			b.WriteString(content[j : j+1])
			i = j + 1
			continue
		}
		if n >= 0 && n < len(args) {
			b.WriteString(args[n])
		}
		i = k + 1
	}
	return b.String()
}

func replaceDollarNumber(content string, args []string) string {
	var b strings.Builder
	for i := 0; i < len(content); i++ {
		if content[i] != '$' {
			b.WriteByte(content[i])
			continue
		}
		j := i + 1
		if j >= len(content) || content[j] < '0' || content[j] > '9' {
			b.WriteByte(content[i])
			continue
		}
		start := j
		for j < len(content) && content[j] >= '0' && content[j] <= '9' {
			j++
		}
		// if next is word char, do not replace
		if j < len(content) && isWordChar(content[j]) {
			b.WriteString(content[i:j])
			i = j - 1
			continue
		}
		idx, err := strconv.Atoi(content[start:j])
		if err != nil {
			b.WriteString(content[i:j])
			i = j - 1
			continue
		}
		if idx >= 0 && idx < len(args) {
			b.WriteString(args[idx])
		}
		i = j - 1
	}
	return b.String()
}

func isWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

