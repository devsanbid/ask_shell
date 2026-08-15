package config

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	DefaultBaseURL = "https://api.x.ai/v1"
	DefaultModel   = "grok-4.6"

	ProviderAuto = "auto"
	ProviderGrok = "grok"
	ProviderAPI  = "api"
)

// Config is runtime settings loaded from the environment, then CLI flags.
type Config struct {
	APIKey   string
	BaseURL  string
	Model    string
	Provider string
}

func Load() Config {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("ASK_BASE_URL")), "/")
	if base == "" {
		base = DefaultBaseURL
	}

	model := strings.TrimSpace(os.Getenv("ASK_MODEL"))
	if model == "" {
		model = DefaultModel
	}

	provider := strings.ToLower(strings.TrimSpace(os.Getenv("ASK_PROVIDER")))
	if provider == "" {
		provider = ProviderAuto
	}

	return Config{
		APIKey:   strings.TrimSpace(os.Getenv("XAI_API_KEY")),
		BaseURL:  base,
		Model:    model,
		Provider: provider,
	}
}

// ResolveProvider picks grok CLI (subscription login) or the paid xAI API.
func (c Config) ResolveProvider() (string, error) {
	switch c.Provider {
	case ProviderGrok:
		if !GrokAvailable() {
			return "", fmt.Errorf("grok CLI not found on PATH\ninstall it, run `grok login`, or use --provider api with XAI_API_KEY")
		}
		return ProviderGrok, nil
	case ProviderAPI:
		if c.APIKey == "" {
			return "", fmt.Errorf("XAI_API_KEY is not set\nget a key at https://console.x.ai or use --provider grok")
		}
		return ProviderAPI, nil
	case ProviderAuto, "":
		if GrokAvailable() {
			return ProviderGrok, nil
		}
		if c.APIKey != "" {
			return ProviderAPI, nil
		}
		return "", fmt.Errorf("no AI backend\nrun `grok login` (uses your Grok CLI account) or set XAI_API_KEY")
	default:
		return "", fmt.Errorf("unknown provider %q (use auto, grok, or api)", c.Provider)
	}
}

func GrokAvailable() bool {
	_, err := exec.LookPath("grok")
	return err == nil
}
