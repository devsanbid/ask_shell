package ai

import "testing"

func TestParseGrokOutputPrefersStructured(t *testing.T) {
	t.Parallel()

	raw := []byte(`{
		"text": "{\"command\":\"wrong\",\"explanation\":\"no\",\"dangerous\":false,\"confidence\":0.1}",
		"structuredOutput": {
			"command": "docker images",
			"explanation": "Lists local Docker images.",
			"dangerous": false,
			"confidence": 0.95
		}
	}`)
	got, err := parseGrokOutput(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Command != "docker images" {
		t.Fatalf("command = %q", got.Command)
	}
	if got.Explanation != "Lists local Docker images." {
		t.Fatalf("explanation = %q", got.Explanation)
	}
}

func TestParseGrokOutputFallsBackToText(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"text":"{\"command\":\"git status\",\"explanation\":\"Show git status.\",\"dangerous\":false,\"confidence\":1}"}`)
	got, err := parseGrokOutput(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Command != "git status" {
		t.Fatalf("command = %q", got.Command)
	}
}
