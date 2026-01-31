package main

import (
	"testing"
)

func TestDetermineTarget(t *testing.T) {
	if determineTarget("gpt-4") != "https://api.openai.com" {
		t.Error("Expected OpenAI endpoint for gpt-4")
	}
	if determineTarget("claude-3") != "https://api.anthropic.com" {
		t.Error("Expected Anthropic endpoint for claude-3")
	}
}
