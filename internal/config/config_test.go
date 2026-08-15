package config

import "testing"

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("XAI_API_KEY", "test-key")
	t.Setenv("ASK_BASE_URL", "https://example.test/v1/")
	t.Setenv("ASK_MODEL", "grok-4.6")
	t.Setenv("ASK_PROVIDER", "api")

	cfg := Load()
	if cfg.APIKey != "test-key" {
		t.Fatalf("APIKey = %q", cfg.APIKey)
	}
	if cfg.BaseURL != "https://example.test/v1" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.Model != "grok-4.6" {
		t.Fatalf("Model = %q", cfg.Model)
	}
	if cfg.Provider != ProviderAPI {
		t.Fatalf("Provider = %q", cfg.Provider)
	}
}

func TestResolveProviderAPIRequiresKey(t *testing.T) {
	cfg := Config{Provider: ProviderAPI}
	if _, err := cfg.ResolveProvider(); err == nil {
		t.Fatal("expected error when API provider has no key")
	}
}
