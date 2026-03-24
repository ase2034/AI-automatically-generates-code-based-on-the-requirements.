package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ClaudeClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
	OnToken    func(token string)
}

func NewClaudeClient(baseURL, apiKey string) *ClaudeClient {
	return &ClaudeClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		model:   "claude-sonnet-4-20250514",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (c *ClaudeClient) Execute(ctx context.Context, tool, input string) (string, error) {
	return c.ExecuteWithRules(ctx, tool, input, "")
}

func (c *ClaudeClient) ExecuteWithRules(ctx context.Context, tool, input, skillRules string) (string, error) {
	systemPrompt := BuildSystemPrompt(tool, skillRules)
	reqBody := map[string]any{
		"model":      c.model,
		"max_tokens": 8192,
		"system":     systemPrompt,
		"messages": []map[string]any{
			{
				"role":    "user",
				"content": input,
			},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/messages", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("api call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("api error %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	var output strings.Builder
	for _, block := range result.Content {
		if block.Type != "text" {
			continue
		}
		output.WriteString(block.Text)
		if c.OnToken != nil {
			c.OnToken(block.Text)
		}
	}

	return output.String(), nil
}
