package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/cuihaoxin/iagent/websearch/internal/llm"
	"github.com/cuihaoxin/iagent/websearch/internal/websearch"
)

func main() {
	var (
		queryFlag  = flag.String("query", "", "Search query (or pass as positional args)")
		output     = flag.String("output", "result", "Output format: result|json")
		timeout    = flag.Duration("timeout", 60*time.Second, "Request timeout")
		maxResults = flag.Int("max-results", 10, "Max results to return")
	)

	var allowedDomains stringSliceFlag
	var blockedDomains stringSliceFlag
	flag.Var(&allowedDomains, "allowed-domain", "Only include results from this domain (repeatable)")
	flag.Var(&blockedDomains, "blocked-domain", "Exclude results from this domain (repeatable)")
	flag.Parse()

	query := strings.TrimSpace(*queryFlag)
	if query == "" && flag.NArg() > 0 {
		query = strings.TrimSpace(strings.Join(flag.Args(), " "))
	}
	if len(query) < 2 {
		fatalf("missing -query (min length 2)")
	}
	if len(allowedDomains) > 0 && len(blockedDomains) > 0 {
		fatalf("cannot specify both -allowed-domain and -blocked-domain")
	}
	if *maxResults <= 0 {
		fatalf("-max-results must be > 0")
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client, err := llm.NewFixedClient(*timeout)
	if err != nil {
		fatalf("%v", err)
	}

	opts := websearch.Options{
		MaxResults:     *maxResults,
		AllowedDomains: []string(allowedDomains),
		BlockedDomains: []string(blockedDomains),
	}

	out, err := websearch.Search(ctx, client, query, opts)
	if err != nil {
		fatalf("%v", err)
	}

	switch *output {
	case "result":
		s := websearch.FormatToolResult(out)
		fmt.Fprint(os.Stdout, s)
		if !strings.HasSuffix(s, "\n") {
			fmt.Fprintln(os.Stdout)
		}
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
	default:
		fatalf("unknown -output %q (expected result|json)", *output)
	}
}

type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, ",") }
func (s *stringSliceFlag) Set(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	*s = append(*s, v)
	return nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stdout, "websearch: "+format+"\n", args...)
	os.Exit(2)
}
