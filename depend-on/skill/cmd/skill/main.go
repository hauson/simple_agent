package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cuihaoxin/iagent/skill/internal/skilltool"
)

func main() {
	var (
		listFlag = flag.Bool("list", false, "List available skills")
		output   = flag.String("output", "result", "Output format: result|json")

		skillsDir = flag.String("skills-dir", "", "Skills root dir (defaults to ./skills or ../skills; or env IAGENT_SKILLS_DIR)")
		skillName = flag.String("skill", "", "Skill name (or pass as first positional arg)")

		includeFrontmatter = flag.Bool("include-frontmatter", false, "Include frontmatter in rendered content")
		noAppendArgs       = flag.Bool("no-append-args", false, "Do not append ARGUMENTS when no placeholders exist")
	)

	var argsFlag stringFlag
	flag.Var(&argsFlag, "args", "Arguments string for the skill (optional)")
	flag.Parse()

	root := strings.TrimSpace(*skillsDir)
	if root == "" {
		root = strings.TrimSpace(os.Getenv("IAGENT_SKILLS_DIR"))
	}
	if root == "" {
		root = defaultSkillsDir()
	}

	if *listFlag {
		skills, err := skilltool.LoadAll(root)
		if err != nil {
			fatalf("skill: %v", err)
		}

		switch *output {
		case "result":
			fmt.Fprint(os.Stdout, skilltool.FormatSkillList(skills))
		case "json":
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(skilltool.ListResultFromSkills(skills))
		default:
			fatalf("skill: unknown -output %q (expected result|json)", *output)
		}
		return
	}

	name := strings.TrimSpace(*skillName)
	argsStr, argsProvided := argsFlag.v, argsFlag.set

	if name == "" && flag.NArg() > 0 {
		name = strings.TrimSpace(flag.Arg(0))
		rest := flag.Args()[1:]
		if len(rest) > 0 {
			argsStr = strings.Join(rest, " ")
			argsProvided = true
		}
	}
	if name == "" {
		fatalf("skill: missing -skill (or positional skill name); or use -list")
	}

	s, err := skilltool.FindByName(root, name)
	if err != nil {
		fatalf("skill: %v", err)
	}

	rendered := s.Content
	if argsProvided {
		rendered, err = skilltool.SubstituteArguments(
			rendered,
			argsStr,
			!*noAppendArgs,
			s.ArgumentNames,
		)
		if err != nil {
			fatalf("skill: %v", err)
		}
	}

	if *includeFrontmatter {
		rendered = s.FrontmatterText + "\n\n" + rendered
	}

	res := skilltool.InvocationResult{
		Skill:        s.Name,
		Args:         argsStrIfProvided(argsProvided, argsStr),
		Path:         s.Path,
		Description:  s.Description,
		AllowedTools: s.AllowedTools,
		Content:      rendered,
	}

	switch *output {
	case "result":
		out := skilltool.FormatInvocationResult(res)
		fmt.Fprint(os.Stdout, out)
		if !strings.HasSuffix(out, "\n") {
			fmt.Fprintln(os.Stdout)
		}
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	default:
		fatalf("skill: unknown -output %q (expected result|json)", *output)
	}
}

type stringFlag struct {
	v   string
	set bool
}

func (s *stringFlag) String() string { return s.v }
func (s *stringFlag) Set(v string) error {
	s.v = v
	s.set = true
	return nil
}

func defaultSkillsDir() string {
	// Prefer ./skills (repo root), else ../skills (when running inside tool dir).
	if dirExists("skills") {
		return "skills"
	}
	if dirExists(filepath.FromSlash("../skills")) {
		return filepath.FromSlash("../skills")
	}
	return "skills"
}

func dirExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func argsStrIfProvided(provided bool, v string) string {
	if !provided {
		return ""
	}
	return v
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stdout, format+"\n", args...)
	os.Exit(2)
}

