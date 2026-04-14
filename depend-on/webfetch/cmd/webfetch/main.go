package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/cuihaoxin/iagent/webfetch/internal/llm"
	"github.com/cuihaoxin/iagent/webfetch/internal/webfetch"
)

func main() {
	var (
		urlFlag  = flag.String("url", "", "URL to fetch (http/https)")
		prompt   = flag.String("prompt", "", "Prompt to apply to fetched content")
		raw      = flag.Bool("raw", false, "Print fetched markdown without LLM processing")
		output   = flag.String("output", "result", "Output format: result|json")

		timeout  = flag.Duration("timeout", 60*time.Second, "HTTP/LLM timeout")
		maxBytes = flag.Int64("max-bytes", 10*1024*1024, "Max bytes to read from HTTP response")

		allowPrivateIPs          = flag.Bool("allow-private-ips", false, "Allow fetching hosts that resolve to private/loopback IPs (SSRF risk)")
		followExternalRedirects  = flag.Bool("follow-external-redirects", false, "Follow redirects to different hosts (SSRF/phishing risk)")
		maxRedirects             = flag.Int("max-redirects", 10, "Max redirect hops (same-host)")
	)
	flag.Parse()

	if *urlFlag == "" {
		fatalf("missing -url")
	}

	if !*raw && *prompt == "" {
		fatalf("missing -prompt (or use -raw)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	llmClient, err := llm.NewFixedClient(*timeout)
	if err != nil {
		if !*raw {
			fatalf("%v", err)
		}
		llmClient = nil
	}

	opts := webfetch.Options{
		Timeout:                 *timeout,
		MaxBytes:                *maxBytes,
		MaxRedirects:            *maxRedirects,
		FollowExternalRedirects: *followExternalRedirects,
		AllowPrivateIPs:         *allowPrivateIPs,
		LLMClient:               llmClient,
	}

	var res webfetch.Result
	if *raw {
		res, err = webfetch.FetchMarkdown(ctx, *urlFlag, opts)
	} else {
		res, err = webfetch.FetchAndPrompt(ctx, *urlFlag, *prompt, opts)
	}
	if err != nil {
		fatalf("%v", err)
	}

	switch *output {
	case "result":
		fmt.Fprint(os.Stdout, res.Result)
		if len(res.Result) == 0 || res.Result[len(res.Result)-1] != '\n' {
			fmt.Fprintln(os.Stdout)
		}
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	default:
		fatalf("unknown -output %q (expected result|json)", *output)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stdout, "webfetch: "+format+"\n", args...)
	os.Exit(2)
}
