package ai

import (
	"context"
	"fmt"

	"ask/internal/config"
	"ask/internal/host"
)

// Translator turns a natural-language request into a shell command.
type Translator interface {
	Translate(ctx context.Context, query string, info host.Info) (Suggestion, error)
}

func NewTranslator(cfg config.Config) (Translator, error) {
	provider, err := cfg.ResolveProvider()
	if err != nil {
		return nil, err
	}
	switch provider {
	case config.ProviderGrok:
		return NewGrokCLI(cfg, nil), nil
	case config.ProviderAPI:
		return NewClient(cfg, nil), nil
	default:
		return nil, fmt.Errorf("unsupported provider %q", provider)
	}
}
