package skilltool

import (
	"strings"
)

func FormatInvocationResult(res InvocationResult) string {
	var b strings.Builder
	b.WriteString("### Skill: ")
	b.WriteString(res.Skill)
	b.WriteString("\nPath: ")
	b.WriteString(res.Path)
	b.WriteString("\n\n")
	b.WriteString(res.Content)
	return b.String()
}

func FormatSkillList(skills []Skill) string {
	var b strings.Builder
	for i, s := range skills {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("- ")
		b.WriteString(s.Name)
		if strings.TrimSpace(s.Description) != "" {
			b.WriteString(": ")
			b.WriteString(strings.TrimSpace(s.Description))
		}
	}
	return b.String()
}

