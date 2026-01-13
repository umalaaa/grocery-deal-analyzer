package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Provider string

const (
	ProviderOpenAI Provider = "openai"
	ProviderGemini Provider = "gemini"
	ProviderClaude Provider = "claude"
)

type Config struct {
	Provider  Provider
	APIKey    string
	BaseURL   string
	Model     string
	MaxTokens int
}

type Client struct {
	cfg        Config
	httpClient *http.Client
}

func NewClient(cfg Config, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	cfg.Provider = Provider(strings.ToLower(strings.TrimSpace(string(cfg.Provider))))
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	cfg.Model = strings.TrimSpace(cfg.Model)
	return &Client{cfg: cfg, httpClient: httpClient}
}

func (c *Client) Analyze(ctx context.Context, prompt string) (string, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return "", errors.New("prompt required")
	}
	switch c.cfg.Provider {
	case ProviderOpenAI:
		return c.callOpenAI(ctx, prompt)
	case ProviderGemini:
		return c.callGemini(ctx, prompt)
	case ProviderClaude:
		return c.callClaude(ctx, prompt)
	default:
		return "", errors.New("unsupported provider")
	}
}

func (c *Client) callOpenAI(ctx context.Context, prompt string) (string, error) {
	if c.cfg.APIKey == "" {
		return "", errors.New("openai api key missing")
	}
	url := defaultIfEmpty(c.cfg.BaseURL, "https://api.openai.com/v1/chat/completions")
	model := defaultIfEmpty(c.cfg.Model, "gpt-4o-mini")
	payload := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens": maxTokens(c.cfg.MaxTokens, 600),
	}
	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := c.doJSON(ctx, url, payload, map[string]string{"Authorization": "Bearer " + c.cfg.APIKey}, &response); err != nil {
		return "", err
	}
	if len(response.Choices) == 0 {
		return "", errors.New("openai empty response")
	}
	return strings.TrimSpace(response.Choices[0].Message.Content), nil
}

func (c *Client) callGemini(ctx context.Context, prompt string) (string, error) {
	if c.cfg.APIKey == "" {
		return "", errors.New("gemini api key missing")
	}
	model := defaultIfEmpty(c.cfg.Model, "gemini-1.5-flash")
	base := defaultIfEmpty(c.cfg.BaseURL, "https://generativelanguage.googleapis.com/v1beta/models/")
	url := strings.TrimRight(base, "/") + "/" + model + ":generateContent?key=" + c.cfg.APIKey
	payload := map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
	}
	var response struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := c.doJSON(ctx, url, payload, nil, &response); err != nil {
		return "", err
	}
	if len(response.Candidates) == 0 || len(response.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("gemini empty response")
	}
	return strings.TrimSpace(response.Candidates[0].Content.Parts[0].Text), nil
}

func (c *Client) callClaude(ctx context.Context, prompt string) (string, error) {
	if c.cfg.APIKey == "" {
		return "", errors.New("anthropic api key missing")
	}
	url := defaultIfEmpty(c.cfg.BaseURL, "https://api.anthropic.com/v1/messages")
	model := defaultIfEmpty(c.cfg.Model, "claude-3-haiku-20240307")
	payload := map[string]any{
		"model":      model,
		"max_tokens": maxTokens(c.cfg.MaxTokens, 600),
		"messages":   []map[string]string{{"role": "user", "content": prompt}},
	}
	var response struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	headers := map[string]string{
		"x-api-key":         c.cfg.APIKey,
		"anthropic-version": "2023-06-01",
	}
	if err := c.doJSON(ctx, url, payload, headers, &response); err != nil {
		return "", err
	}
	if len(response.Content) == 0 {
		return "", errors.New("claude empty response")
	}
	return strings.TrimSpace(response.Content[0].Text), nil
}

func (c *Client) doJSON(ctx context.Context, url string, payload any, headers map[string]string, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New("ai provider request failed")
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func defaultIfEmpty(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func maxTokens(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}
