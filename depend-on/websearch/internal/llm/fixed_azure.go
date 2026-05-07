package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// NOTE: These values are provided via env vars at runtime.
const (
	azureModel = "deepseek-v4-pro"
)

var (
	azureChatCompletionsURL string
	azureBearerToken        string
)

type Client interface {
	Complete(ctx context.Context, systemPrompt string, userPrompt string, maxTokens int) (string, error)
}

type azureFixedClient struct {
	endpoint string
	token    string
	model    string
	http     *http.Client
}

func NewFixedClient(timeout time.Duration) (Client, error) {
	azureChatCompletionsURL = strings.TrimSpace(os.Getenv("OPENAI_LLM_URL"))
	azureBearerToken = strings.TrimSpace(os.Getenv("OPENAI_LLM_TOKEN"))

	if strings.TrimSpace(azureChatCompletionsURL) == "" {
		return nil, errors.New("missing env OPENAI_LLM_URL")
	}
	if strings.TrimSpace(azureBearerToken) == "" {
		return nil, errors.New("missing env OPENAI_LLM_TOKEN")
	}
	if strings.TrimSpace(azureModel) == "" {
		return nil, errors.New("missing hardcoded model")
	}
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &azureFixedClient{
		endpoint: azureChatCompletionsURL,
		token:    azureBearerToken,
		model:    azureModel,
		http:     &http.Client{Timeout: timeout},
	}, nil
}

func (c *azureFixedClient) Complete(ctx context.Context, systemPrompt string, userPrompt string, maxTokens int) (string, error) {
	if maxTokens <= 0 {
		maxTokens = 1024
	}
	reqBody := map[string]any{
		"model": c.model,
		"messages": []map[string]any{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature":           0.2,
		"max_completion_tokens": maxTokens,
		"stream":                false,
	}
	b, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("azure %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Text string `json:"text"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", errors.New("azure response has no choices")
	}
	if out.Choices[0].Message.Content != "" {
		return out.Choices[0].Message.Content, nil
	}
	if out.Choices[0].Text != "" {
		return out.Choices[0].Text, nil
	}
	return "", errors.New("azure response has empty content")
}
