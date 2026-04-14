package webfetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cuihaoxin/iagent/webfetch/internal/htmlmd"
	"github.com/cuihaoxin/iagent/webfetch/internal/llm"
	"github.com/cuihaoxin/iagent/webfetch/internal/ssrf"
)

const (
	MaxMarkdownLength = 100_000
)

type Options struct {
	Timeout                 time.Duration
	MaxBytes                int64
	MaxRedirects            int
	FollowExternalRedirects bool
	AllowPrivateIPs         bool

	LLMClient llm.Client
}

type Result struct {
	Bytes      int    `json:"bytes"`
	Code       int    `json:"code"`
	CodeText   string `json:"codeText"`
	Result     string `json:"result"`
	DurationMs int64  `json:"durationMs"`
	URL        string `json:"url"`
}

type RedirectInfo struct {
	OriginalURL string
	RedirectURL string
	StatusCode  int
}

func FetchMarkdown(ctx context.Context, rawURL string, opts Options) (Result, error) {
	start := time.Now()

	md, meta, redir, err := fetchMarkdown(ctx, rawURL, opts)
	if err != nil {
		return Result{}, err
	}
	if redir != nil {
		msg := redirectMessage(rawURL, *redir, "")
		return Result{
			Bytes:      len([]byte(msg)),
			Code:       redir.StatusCode,
			CodeText:   http.StatusText(redir.StatusCode),
			Result:     msg,
			DurationMs: time.Since(start).Milliseconds(),
			URL:        rawURL,
		}, nil
	}

	res := Result{
		Bytes:       meta.Bytes,
		Code:        meta.Code,
		CodeText:    meta.CodeText,
		Result:      md,
		DurationMs:  time.Since(start).Milliseconds(),
		URL:         rawURL,
	}
	return res, nil
}

func FetchAndPrompt(ctx context.Context, rawURL string, prompt string, opts Options) (Result, error) {
	start := time.Now()

	if strings.TrimSpace(prompt) == "" {
		return Result{}, errors.New("prompt is empty")
	}
	if opts.LLMClient == nil {
		return Result{}, errors.New("no llm configured (use -raw)")
	}

	md, meta, redir, err := fetchMarkdown(ctx, rawURL, opts)
	if err != nil {
		return Result{}, err
	}
	if redir != nil {
		msg := redirectMessage(rawURL, *redir, prompt)
		return Result{
			Bytes:      len([]byte(msg)),
			Code:       redir.StatusCode,
			CodeText:   http.StatusText(redir.StatusCode),
			Result:     msg,
			DurationMs: time.Since(start).Milliseconds(),
			URL:        rawURL,
		}, nil
	}

	modelPrompt := makeSecondaryPrompt(md, prompt)
	out, err := opts.LLMClient.Complete(ctx, modelPrompt)
	if err != nil {
		return Result{}, err
	}

	res := Result{
		Bytes:      meta.Bytes,
		Code:       meta.Code,
		CodeText:   meta.CodeText,
		Result:     out,
		DurationMs: time.Since(start).Milliseconds(),
		URL:        rawURL,
	}
	return res, nil
}

type fetchMeta struct {
	Bytes        int
	Code         int
	CodeText     string
}

func fetchMarkdown(ctx context.Context, rawURL string, opts Options) (string, fetchMeta, *RedirectInfo, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = 60 * time.Second
	}
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 10 * 1024 * 1024
	}
	if opts.MaxRedirects <= 0 {
		opts.MaxRedirects = 10
	}

	parsed, err := ssrf.ValidateURL(rawURL)
	if err != nil {
		return "", fetchMeta{}, nil, err
	}
	if !opts.AllowPrivateIPs {
		if err := ssrf.CheckHostIsPublic(ctx, parsed.Hostname(), 5*time.Second); err != nil {
			return "", fetchMeta{}, nil, err
		}
	}

	// Upgrade http to https.
	upgraded := *parsed
	if upgraded.Scheme == "http" {
		upgraded.Scheme = "https"
	}

	client := &http.Client{
		Timeout: opts.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// We handle redirects ourselves.
			return http.ErrUseLastResponse
		},
	}

	current := upgraded.String()
	original := current
	for depth := 0; depth <= opts.MaxRedirects; depth++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, current, nil)
		if err != nil {
			return "", fetchMeta{}, nil, err
		}
		req.Header.Set("Accept", "text/markdown, text/html, */*")
		req.Header.Set("User-Agent", "webfetch-go/0.1")

		resp, err := client.Do(req)
		if err != nil {
			return "", fetchMeta{}, nil, err
		}

		if isRedirectStatus(resp.StatusCode) {
			loc := resp.Header.Get("Location")
			_ = resp.Body.Close()
			if loc == "" {
				return "", fetchMeta{}, nil, errors.New("redirect missing Location header")
			}
			next := resolveRedirect(current, loc)
			if isPermittedRedirect(current, next) {
				current = next
				continue
			}
			if opts.FollowExternalRedirects {
				current = next
				continue
			}
			return "", fetchMeta{}, &RedirectInfo{
				OriginalURL: original,
				RedirectURL: next,
				StatusCode:  resp.StatusCode,
			}, nil
		}

		body, err := readLimited(resp.Body, opts.MaxBytes)
		_ = resp.Body.Close()
		if err != nil {
			return "", fetchMeta{}, nil, err
		}

		ct := resp.Header.Get("Content-Type")
		ct = strings.TrimSpace(ct)
		if ct == "" {
			ct = http.DetectContentType(body)
		}

		text := string(body)
		md := text
		if strings.Contains(strings.ToLower(ct), "text/html") {
			if converted, err := htmlmd.Convert(text); err == nil {
				md = converted
			}
		}

		meta := fetchMeta{
			Bytes:        len(body),
			Code:         resp.StatusCode,
			CodeText:     http.StatusText(resp.StatusCode),
		}

		return md, meta, nil, nil
	}

	return "", fetchMeta{}, nil, fmt.Errorf("too many redirects (exceeded %d)", opts.MaxRedirects)
}

func makeSecondaryPrompt(markdownContent string, prompt string) string {
	truncated := markdownContent
	if len(truncated) > MaxMarkdownLength {
		truncated = truncated[:MaxMarkdownLength] + "\n\n[Content truncated due to length...]\n"
	}
	guidelines := `Provide a concise response based only on the content above. In your response:
 - Enforce a strict 125-character maximum for quotes from any source document.
 - Use quotation marks for exact language from articles; any language outside of the quotation should never be word-for-word the same.`
	return "\nWeb page content:\n---\n" + truncated + "\n---\n\n" + prompt + "\n\n" + guidelines + "\n"
}

func redirectMessage(originalInput string, r RedirectInfo, prompt string) string {
	statusText := http.StatusText(r.StatusCode)
	if statusText == "" {
		statusText = "Redirect"
	}
	return fmt.Sprintf(`REDIRECT DETECTED: The URL redirects to a different host.

Original URL: %s
Redirect URL: %s
Status: %d %s

To complete your request, fetch the redirected URL with the same prompt:
- url: "%s"
- prompt: "%s"`, r.OriginalURL, r.RedirectURL, r.StatusCode, statusText, r.RedirectURL, prompt)
}

func isRedirectStatus(code int) bool {
	return code == 301 || code == 302 || code == 307 || code == 308
}

func resolveRedirect(baseURL string, loc string) string {
	u, err := url.Parse(loc)
	if err == nil && u.IsAbs() {
		return u.String()
	}
	b, err := url.Parse(baseURL)
	if err != nil {
		return loc
	}
	return b.ResolveReference(u).String()
}

func isPermittedRedirect(originalURL string, redirectURL string) bool {
	po, err := url.Parse(originalURL)
	if err != nil {
		return false
	}
	pr, err := url.Parse(redirectURL)
	if err != nil {
		return false
	}
	if po.Scheme != pr.Scheme {
		return false
	}
	if po.Port() != pr.Port() {
		return false
	}
	if pr.User != nil {
		return false
	}
	stripWww := func(h string) string { return strings.TrimPrefix(h, "www.") }
	return stripWww(strings.ToLower(po.Hostname())) == stripWww(strings.ToLower(pr.Hostname()))
}

func readLimited(r io.Reader, max int64) ([]byte, error) {
	lr := io.LimitReader(r, max+1)
	b, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("response too large (>%d bytes)", max)
	}
	return b, nil
}
