package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cuihaoxin/iagent/websearch/internal/llm"
)

type Options struct {
	MaxResults     int
	AllowedDomains []string
	BlockedDomains []string
}

type SearchHit struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type SearchResult struct {
	ToolUseID string      `json:"tool_use_id"`
	Content   []SearchHit `json:"content"`
}

// Output mirrors claude-code's WebSearchTool output schema.
type Output struct {
	Query           string  `json:"query"`
	Results         []any   `json:"results"`
	DurationSeconds float64 `json:"durationSeconds"`
}

func Search(ctx context.Context, client llm.Client, query string, opts Options) (Output, error) {
	query = strings.TrimSpace(query)
	if len(query) < 2 {
		return Output{}, errors.New("query must be at least 2 characters")
	}
	if len(opts.AllowedDomains) > 0 && len(opts.BlockedDomains) > 0 {
		return Output{}, errors.New("cannot specify both allowed_domains and blocked_domains")
	}
	if client == nil {
		return Output{}, errors.New("missing llm client")
	}
	if opts.MaxResults <= 0 {
		opts.MaxResults = 10
	}

	start := time.Now()

	systemPrompt := "You are a web search tool. You can access the public web."
	userPrompt := buildSearchJSONPrompt(query, opts)
	raw, err := client.Complete(ctx, systemPrompt, userPrompt, 1024)
	if err != nil {
		return Output{}, err
	}

	out, err := parseModelJSON(raw, query, time.Since(start).Seconds())
	if err != nil {
		return Output{}, err
	}
	return out, nil
}

type modelJSON struct {
	Results    []SearchHit `json:"results"`
	Commentary string      `json:"commentary,omitempty"`
}

func parseModelJSON(raw string, query string, durationSeconds float64) (Output, error) {
	raw = strings.TrimSpace(raw)
	var mj modelJSON
	if err := json.Unmarshal([]byte(raw), &mj); err != nil {
		const max = 400
		snippet := raw
		if len(snippet) > max {
			snippet = snippet[:max] + "..."
		}
		return Output{}, fmt.Errorf("model output is not valid JSON: %v; output=%q", err, snippet)
	}

	out := Output{
		Query:           query,
		Results:         make([]any, 0, 2),
		DurationSeconds: durationSeconds,
	}
	out.Results = append(out.Results, SearchResult{
		ToolUseID: "search-1",
		Content:   mj.Results,
	})
	if strings.TrimSpace(mj.Commentary) != "" {
		out.Results = append(out.Results, strings.TrimSpace(mj.Commentary))
	}
	return out, nil
}

func buildSearchJSONPrompt(query string, opts Options) string {
	var b strings.Builder
	b.WriteString("Perform a web search and return ONLY valid JSON.\n\n")
	b.WriteString("Task:\n")
	fmt.Fprintf(&b, "- Query: %q\n", query)
	fmt.Fprintf(&b, "- Max results: %d\n", opts.MaxResults)
	if len(opts.AllowedDomains) > 0 {
		fmt.Fprintf(&b, "- Allowed domains only: %s\n", strings.Join(opts.AllowedDomains, ", "))
	}
	if len(opts.BlockedDomains) > 0 {
		fmt.Fprintf(&b, "- Blocked domains: %s\n", strings.Join(opts.BlockedDomains, ", "))
	}
	b.WriteString("\nOutput JSON schema (no markdown, no extra text):\n")
	b.WriteString(`{"results":[{"title":"...","url":"https://..."}],"commentary":"optional short notes"}`)
	b.WriteString("\n\nRules:\n")
	b.WriteString("- results must contain real, working URLs.\n")
	b.WriteString("- follow domain constraints strictly.\n")
	b.WriteString("- do not include tracking/redirect URLs when you can provide the canonical URL.\n")
	return b.String()
}

func FormatToolResult(out Output) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Web search results for query: %q\n\n", out.Query)

	for _, item := range out.Results {
		if item == nil {
			continue
		}
		switch v := item.(type) {
		case string:
			if strings.TrimSpace(v) == "" {
				continue
			}
			b.WriteString(v)
			b.WriteString("\n\n")
		case SearchResult:
			if len(v.Content) > 0 {
				j, _ := json.Marshal(v.Content)
				fmt.Fprintf(&b, "Links: %s\n\n", string(j))
			} else {
				b.WriteString("No links found.\n\n")
			}
		case map[string]any:
			// When Output is decoded from JSON, SearchResult elements may be maps.
			j, _ := json.Marshal(v)
			fmt.Fprintf(&b, "Links: %s\n\n", string(j))
		default:
			j, _ := json.Marshal(v)
			if len(j) > 0 {
				b.Write(j)
				b.WriteString("\n\n")
			}
		}
	}

	b.WriteString("\nREMINDER: You MUST include the sources above in your response to the user using markdown hyperlinks.")
	return strings.TrimSpace(b.String())
}
