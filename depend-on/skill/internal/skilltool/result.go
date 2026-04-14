package skilltool

type InvocationResult struct {
	Skill        string   `json:"skill"`
	Args         string   `json:"args,omitempty"`
	Path         string   `json:"path"`
	Description  string   `json:"description,omitempty"`
	AllowedTools []string `json:"allowedTools,omitempty"`
	Content      string   `json:"content"`
}

type ListedSkill struct {
	Name         string   `json:"name"`
	Path         string   `json:"path"`
	Description  string   `json:"description,omitempty"`
	AllowedTools []string `json:"allowedTools,omitempty"`
}

type ListResult struct {
	Skills []ListedSkill `json:"skills"`
}

func ListResultFromSkills(skills []Skill) ListResult {
	out := make([]ListedSkill, 0, len(skills))
	for _, s := range skills {
		out = append(out, ListedSkill{
			Name:         s.Name,
			Path:         s.Path,
			Description:  s.Description,
			AllowedTools: s.AllowedTools,
		})
	}
	return ListResult{Skills: out}
}

