package skilltool

import "testing"

func TestParseFrontmatterMarkdown(t *testing.T) {
	in := `---
name: pdf-to-word
description: Convert PDF to docx
allowed-tools: Read, Write, Bash
arguments: input output
---

# Title

User provides: $ARGUMENTS
`

	p, err := ParseFrontmatterMarkdown(in)
	if err != nil {
		t.Fatalf("ParseFrontmatterMarkdown: %v", err)
	}
	if p.Frontmatter.Name != "pdf-to-word" {
		t.Fatalf("name=%q", p.Frontmatter.Name)
	}
	if p.Frontmatter.Description != "Convert PDF to docx" {
		t.Fatalf("desc=%q", p.Frontmatter.Description)
	}
	if len(p.Frontmatter.AllowedTools) != 3 {
		t.Fatalf("allowedTools=%v", p.Frontmatter.AllowedTools)
	}
	if len(p.Frontmatter.Arguments) != 2 || p.Frontmatter.Arguments[0] != "input" {
		t.Fatalf("arguments=%v", p.Frontmatter.Arguments)
	}
	if p.Body == "" || p.Body[0] != '#' {
		t.Fatalf("body=%q", p.Body)
	}
}

