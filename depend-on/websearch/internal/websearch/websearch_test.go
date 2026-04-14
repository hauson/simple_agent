package websearch

import (
	"testing"
)

func TestParseModelJSON(t *testing.T) {
	raw := `{"results":[{"title":"Example","url":"https://example.com"}],"commentary":"Done."}`
	out, err := parseModelJSON(raw, "test query", 1.23)
	if err != nil {
		t.Fatalf("parseModelJSON error: %v", err)
	}
	if out.Query != "test query" {
		t.Fatalf("query mismatch: %q", out.Query)
	}
	if out.DurationSeconds != 1.23 {
		t.Fatalf("duration mismatch: %v", out.DurationSeconds)
	}
	if len(out.Results) != 2 {
		t.Fatalf("expected 2 results, got %d: %#v", len(out.Results), out.Results)
	}
	sr, ok := out.Results[0].(SearchResult)
	if !ok {
		t.Fatalf("first result not SearchResult: %#v", out.Results[0])
	}
	if sr.ToolUseID != "search-1" || len(sr.Content) != 1 || sr.Content[0].URL != "https://example.com" {
		t.Fatalf("search result mismatch: %#v", sr)
	}
	if s, ok := out.Results[1].(string); !ok || s != "Done." {
		t.Fatalf("commentary mismatch: %#v", out.Results[1])
	}
}
