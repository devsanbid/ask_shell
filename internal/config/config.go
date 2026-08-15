package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	DefaultBaseURL = "https://api.x.ai/v1"
	DefaultModel   = "grok-4.6"
)

// Config is runtime settings loaded from the environment, then CLI flags.
type Config struct {
	APIKey  string
	BaseURL string
	Model   string
}

func Load() (Config, error) {
	key := strings.TrimSpace(os.Getenv("XAI_API_KEY"))
	if key == "" {
		return Config{}, fmt.Errorf("XAI_API_KEY is not set\nget a key at https://console.x.ai and run: export XAI_API_KEY=...")
	}

	base := strings.TrimRight(strings.TrimSpace(os.Getenv("ASK_BASE_URL")), "/")
	if base == "" {
		base = DefaultBaseURL
	}

	model := strings.TrimSpace(os.Getenv("ASK_MODEL"))
	if model == "" {
		model = DefaultModel
	}

	return Config{APIKey: key, BaseURL: base, Model: model}, nil
}
