package ai

import "testing"

func TestBuildDealPrompt(t *testing.T) {
	prompt := BuildDealPrompt(nil)
	if prompt == "" {
		t.Fatalf("expected prompt")
	}
}
