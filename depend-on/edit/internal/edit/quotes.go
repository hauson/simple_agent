package edit

import (
	"strings"
	"unicode"
)

const (
	leftSingleCurlyQuote  = "‘"
	rightSingleCurlyQuote = "’"
	leftDoubleCurlyQuote  = "“"
	rightDoubleCurlyQuote = "”"
)

func normalizeQuotes(s string) string {
	s = strings.ReplaceAll(s, leftSingleCurlyQuote, "'")
	s = strings.ReplaceAll(s, rightSingleCurlyQuote, "'")
	s = strings.ReplaceAll(s, leftDoubleCurlyQuote, `"`)
	s = strings.ReplaceAll(s, rightDoubleCurlyQuote, `"`)
	return s
}

// findActualString searches for oldString in fileContent, accounting for quote normalization
// (curly quotes in file, straight quotes in input).
//
// Returns empty string if not found.
func findActualString(fileContent, oldString string) string {
	if strings.Contains(fileContent, oldString) {
		return oldString
	}

	normalizedSearch := normalizeQuotes(oldString)
	normalizedFile := normalizeQuotes(fileContent)
	byteIdx := strings.Index(normalizedFile, normalizedSearch)
	if byteIdx == -1 {
		return ""
	}

	// Keep behavior close to claude-code: assume same rune length.
	// Use rune slicing to avoid breaking multi-byte characters.
	fileRunes := []rune(fileContent)
	searchRunes := []rune(oldString)
	// Convert byte offset in normalizedFile to rune index.
	runeIdx := len([]rune(normalizedFile[:byteIdx]))
	if runeIdx+len(searchRunes) > len(fileRunes) {
		return ""
	}
	return string(fileRunes[runeIdx : runeIdx+len(searchRunes)])
}

func preserveQuoteStyle(oldString, actualOldString, newString string) string {
	if oldString == actualOldString {
		return newString
	}

	hasDouble := strings.Contains(actualOldString, leftDoubleCurlyQuote) || strings.Contains(actualOldString, rightDoubleCurlyQuote)
	hasSingle := strings.Contains(actualOldString, leftSingleCurlyQuote) || strings.Contains(actualOldString, rightSingleCurlyQuote)
	if !hasDouble && !hasSingle {
		return newString
	}

	out := newString
	if hasDouble {
		out = applyCurlyDoubleQuotes(out)
	}
	if hasSingle {
		out = applyCurlySingleQuotes(out)
	}
	return out
}

func isOpeningContext(chars []rune, index int) bool {
	if index == 0 {
		return true
	}
	prev := chars[index-1]
	switch prev {
	case ' ', '\t', '\n', '\r', '(', '[', '{', '\u2014', '\u2013':
		return true
	default:
		return false
	}
}

func applyCurlyDoubleQuotes(s string) string {
	chars := []rune(s)
	out := make([]rune, 0, len(chars))
	for i, ch := range chars {
		if ch == '"' {
			if isOpeningContext(chars, i) {
				out = append(out, []rune(leftDoubleCurlyQuote)[0])
			} else {
				out = append(out, []rune(rightDoubleCurlyQuote)[0])
			}
			continue
		}
		out = append(out, ch)
	}
	return string(out)
}

func applyCurlySingleQuotes(s string) string {
	chars := []rune(s)
	out := make([]rune, 0, len(chars))
	for i, ch := range chars {
		if ch != '\'' {
			out = append(out, ch)
			continue
		}

		// Don't convert apostrophes in contractions (e.g., don't, it's).
		var prev, next rune
		hasPrev := i > 0
		hasNext := i < len(chars)-1
		if hasPrev {
			prev = chars[i-1]
		}
		if hasNext {
			next = chars[i+1]
		}

		prevIsLetter := hasPrev && unicode.IsLetter(prev)
		nextIsLetter := hasNext && unicode.IsLetter(next)
		if prevIsLetter && nextIsLetter {
			out = append(out, []rune(rightSingleCurlyQuote)[0])
			continue
		}

		if isOpeningContext(chars, i) {
			out = append(out, []rune(leftSingleCurlyQuote)[0])
		} else {
			out = append(out, []rune(rightSingleCurlyQuote)[0])
		}
	}
	return string(out)
}
