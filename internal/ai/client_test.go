package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenAIAnalyze(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"summary"}}]}`))
	}))
	defer server.Close()

	client := NewClient(Config{Provider: ProviderOpenAI, APIKey: "key", BaseURL: server.URL, Model: "test"}, server.Client())
	result, err := client.Analyze(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "summary" {
		t.Fatalf("unexpected result: %s", result)
	}
}

func TestGeminiAnalyze(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"summary"}]}}]}`))
	}))
	defer server.Close()

	client := NewClient(Config{Provider: ProviderGemini, APIKey: "key", BaseURL: server.URL, Model: "test"}, server.Client())
	result, err := client.Analyze(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "summary" {
		t.Fatalf("unexpected result: %s", result)
	}
}

func TestClaudeAnalyze(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"text":"summary"}]}`))
	}))
	defer server.Close()

	client := NewClient(Config{Provider: ProviderClaude, APIKey: "key", BaseURL: server.URL, Model: "test"}, server.Client())
	result, err := client.Analyze(context.Background(), "prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "summary" {
		t.Fatalf("unexpected result: %s", result)
	}
}
