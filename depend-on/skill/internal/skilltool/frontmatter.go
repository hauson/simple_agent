package skilltool

import (
	"bufio"
	"errors"
	"strings"
)

type Frontmatter struct {
	Name         string
	Description  string
	AllowedTools []string
	Arguments    []string // named arguments, space-separated in frontmatter
}

type ParsedMarkdown struct {
	FrontmatterText string
	Frontmatter     Frontmatter
	Body            string
}

func ParseFrontmatterMarkdown(s string) (ParsedMarkdown, error) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimPrefix(s, "\uFEFF")

	if !strings.HasPrefix(s, "---\n") {
		return ParsedMarkdown{Body: s}, nil
	}

	// Find the closing frontmatter delimiter at start of a line.
	end := strings.Index(s[4:], "\n---\n")
	if end == -1 {
		return ParsedMarkdown{}, errors.New("unterminated frontmatter (missing closing ---)")
	}

	front := s[4 : 4+end]
	body := s[4+end+5:] // "\n---\n" is 5 bytes

	fm, err := parseFrontmatterKeyValues(front)
	if err != nil {
		return ParsedMarkdown{}, err
	}

	return ParsedMarkdown{
		FrontmatterText: strings.TrimSpace(front),
		Frontmatter:     fm,
		Body:            strings.TrimPrefix(body, "\n"),
	}, nil
}

func parseFrontmatterKeyValues(front string) (Frontmatter, error) {
	var fm Frontmatter
	sc := bufio.NewScanner(strings.NewReader(front))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)

		switch strings.ToLower(key) {
		case "name":
			fm.Name = trimQuotes(val)
		case "description":
			fm.Description = trimQuotes(val)
		case "allowed-tools":
			fm.AllowedTools = splitCSV(val)
		case "arguments":
			// Claude Code supports either string or list; this repo mainly uses strings.
			fm.Arguments = splitWords(val)
		}
	}
	if err := sc.Err(); err != nil {
		return Frontmatter{}, err
	}
	return fm, nil
}

func trimQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func splitCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = trimQuotes(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitWords(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	fields := strings.Fields(s)
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		f = trimQuotes(f)
		if f != "" && !isAllDigits(f) {
			out = append(out, f)
		}
	}
	return out
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

