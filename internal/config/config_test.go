package config

import "testing"

func TestLoadRequiresAPIKey(t *testing.T) {
	t.Setenv("XAI_API_KEY", "")
	t.Setenv("ASK_BASE_URL", "")
	t.Setenv("ASK_MODEL", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error when XAI_API_KEY is empty")
	}
}

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("XAI_API_KEY", "test-key")
	t.Setenv("ASK_BASE_URL", "https://example.test/v1/")
	t.Setenv("ASK_MODEL", "grok-4.6")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "test-key" {
		t.Fatalf("APIKey = %q", cfg.APIKey)
	}
	if cfg.BaseURL != "https://example.test/v1" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.Model != "grok-4.6" {
		t.Fatalf("Model = %q", cfg.Model)
	}
}
