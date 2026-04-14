package skilltool

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Skill struct {
	Name            string
	Description     string
	AllowedTools    []string
	ArgumentNames   []string
	Path            string
	FrontmatterText string
	Content         string // markdown without frontmatter
}

func LoadAll(skillsRoot string) ([]Skill, error) {
	skillsRoot = strings.TrimSpace(skillsRoot)
	if skillsRoot == "" {
		return nil, errors.New("skills root is empty")
	}

	var paths []string
	a, _ := filepath.Glob(filepath.Join(skillsRoot, "*", "SKILL.md"))
	b, _ := filepath.Glob(filepath.Join(skillsRoot, "*.md"))
	paths = append(paths, a...)
	paths = append(paths, b...)

	seen := make(map[string]bool, len(paths))
	out := make([]Skill, 0, len(paths))
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		s, err := LoadFromFile(p)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", p, err)
		}
		if s.Name == "" {
			// Fallback: directory name or file base (without ext).
			s.Name = inferNameFromPath(p)
		}
		out = append(out, s)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func FindByName(skillsRoot, name string) (Skill, error) {
	name = strings.TrimSpace(strings.TrimPrefix(name, "/"))
	if name == "" {
		return Skill{}, errors.New("skill name is empty")
	}

	skills, err := LoadAll(skillsRoot)
	if err != nil {
		return Skill{}, err
	}

	for _, s := range skills {
		if s.Name == name {
			return s, nil
		}
	}
	return Skill{}, fmt.Errorf("unknown skill %q (searched under %s)", name, skillsRoot)
}

func LoadFromFile(path string) (Skill, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Skill{}, err
	}

	parsed, err := ParseFrontmatterMarkdown(string(b))
	if err != nil {
		return Skill{}, err
	}

	abs, _ := filepath.Abs(path)
	return Skill{
		Name:            parsed.Frontmatter.Name,
		Description:     parsed.Frontmatter.Description,
		AllowedTools:    parsed.Frontmatter.AllowedTools,
		ArgumentNames:   parsed.Frontmatter.Arguments,
		Path:            abs,
		FrontmatterText: parsed.FrontmatterText,
		Content:         parsed.Body,
	}, nil
}

func inferNameFromPath(path string) string {
	base := filepath.Base(path)
	if strings.EqualFold(base, "SKILL.md") {
		return filepath.Base(filepath.Dir(path))
	}
	if strings.HasSuffix(strings.ToLower(base), ".md") {
		return strings.TrimSuffix(base, filepath.Ext(base))
	}
	return base
}

