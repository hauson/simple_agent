package htmlmd

import (
	"html"
	"regexp"
	"strings"
)

// Convert turns HTML into a Markdown-ish plaintext form.
// This is a best-effort converter meant for web fetch summarization, not full fidelity.
func Convert(htmlText string) (string, error) {
	if strings.TrimSpace(htmlText) == "" {
		return "", nil
	}
	s := htmlText
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")

	// Drop script/style/noscript blocks early.
	s = reScriptStyle.ReplaceAllString(s, "")

	// Structural-ish conversions before stripping tags.
	for i := 6; i >= 1; i-- {
		s = headingRegex[i].ReplaceAllStringFunc(s, func(m string) string {
			sub := headingRegex[i].FindStringSubmatch(m)
			if len(sub) < 2 {
				return m
			}
			return "\n\n" + strings.Repeat("#", i) + " " + sub[1] + "\n\n"
		})
	}

	s = rePreOpen.ReplaceAllString(s, "\n\n```\n")
	s = rePreClose.ReplaceAllString(s, "\n```\n\n")
	s = reBr.ReplaceAllString(s, "\n")

	s = reLiOpen.ReplaceAllString(s, "\n- ")
	s = rePDivOpen.ReplaceAllString(s, "\n\n")
	s = reBlockClose.ReplaceAllString(s, "\n\n")

	// Links/images (best effort).
	s = reImg.ReplaceAllString(s, "![${alt}](${src})")
	s = reLink.ReplaceAllString(s, "[${text}](${href})")

	// Inline code.
	s = reCodeOpen.ReplaceAllString(s, "`")
	s = reCodeClose.ReplaceAllString(s, "`")

	// Strip remaining tags and unescape entities.
	s = reTags.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")

	// Normalize whitespace, but preserve code fences.
	lines := strings.Split(s, "\n")
	inFence := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			lines[i] = strings.TrimSpace(line)
			continue
		}
		if inFence {
			// Keep code lines as-is (just trim trailing spaces).
			lines[i] = strings.TrimRight(line, " \t")
			continue
		}
		line = strings.ReplaceAll(line, "\t", " ")
		line = reWS.ReplaceAllString(line, " ")
		lines[i] = strings.TrimSpace(line)
	}
	s = strings.Join(lines, "\n")

	// Collapse excessive blank lines.
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	s = strings.TrimSpace(s)
	if s != "" {
		s += "\n"
	}
	return s, nil
}

var (
	// Go's regexp (RE2) doesn't support backreferences like \1, so use explicit alternation.
	reScriptStyle = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>|<style[^>]*>.*?</style>|<noscript[^>]*>.*?</noscript>`)
	reTags        = regexp.MustCompile(`(?s)<[^>]+>`)
	reWS          = regexp.MustCompile(`\s+`)

	reBr       = regexp.MustCompile(`(?i)<br\s*/?>`)
	rePreOpen  = regexp.MustCompile(`(?i)<pre[^>]*>`)
	rePreClose = regexp.MustCompile(`(?i)</pre\s*>`)

	reCodeOpen  = regexp.MustCompile(`(?i)<code[^>]*>`)
	reCodeClose = regexp.MustCompile(`(?i)</code\s*>`)

	reLiOpen     = regexp.MustCompile(`(?i)<li[^>]*>`)
	rePDivOpen   = regexp.MustCompile(`(?i)<(p|div|section|article|main|header|footer|aside)[^>]*>`)
	reBlockClose = regexp.MustCompile(`(?i)</(p|div|section|article|main|header|footer|aside|tr|ul|ol|li)\s*>`)

	reLink = regexp.MustCompile(`(?is)<a[^>]*href\s*=\s*["'](?P<href>[^"']+)["'][^>]*>(?P<text>.*?)</a>`)
	reImg  = regexp.MustCompile(`(?is)<img[^>]*alt\s*=\s*["'](?P<alt>[^"']*)["'][^>]*src\s*=\s*["'](?P<src>[^"']+)["'][^>]*>`)
)

var headingRegex = map[int]*regexp.Regexp{
	1: regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`),
	2: regexp.MustCompile(`(?is)<h2[^>]*>(.*?)</h2>`),
	3: regexp.MustCompile(`(?is)<h3[^>]*>(.*?)</h3>`),
	4: regexp.MustCompile(`(?is)<h4[^>]*>(.*?)</h4>`),
	5: regexp.MustCompile(`(?is)<h5[^>]*>(.*?)</h5>`),
	6: regexp.MustCompile(`(?is)<h6[^>]*>(.*?)</h6>`),
}
