package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"ask/internal/config"
	"ask/internal/host"
)

const grokSchema = `{"type":"object","properties":{"command":{"type":"string"},"explanation":{"type":"string"},"dangerous":{"type":"boolean"},"confidence":{"type":"number"}},"required":["command","explanation","dangerous","confidence"]}`

type commandRunner func(ctx context.Context, name string, args []string, env []string) ([]byte, error)

// GrokCLI uses the official `grok` binary and your grok.com login.
// This is not the paid xAI API key.
type GrokCLI struct {
	cfg config.Config
	bin string
	run commandRunner
}

func NewGrokCLI(cfg config.Config, run commandRunner) *GrokCLI {
	if run == nil {
		run = runCommand
	}
	return &GrokCLI{cfg: cfg, bin: "grok", run: run}
}

func (g *GrokCLI) Translate(ctx context.Context, query string, info host.Info) (Suggestion, error) {
	args := []string{
		"--no-memory",
		"--no-plan",
		"--no-subagents",
		"--disable-web-search",
		"--max-turns", "1",
		"--permission-mode", "dontAsk",
		"--output-format", "json",
		"--json-schema", grokSchema,
		"--system-prompt-override", systemPrompt,
		"--verbatim",
		"-p", userPrompt(query, info),
	}
	if g.cfg.Model != "" {
		args = append([]string{"-m", g.cfg.Model}, args...)
	}

	out, err := g.run(ctx, g.bin, args, grokChildEnv())
	if err != nil {
		return Suggestion{}, fmt.Errorf("grok CLI: %w", err)
	}
	return parseGrokOutput(out)
}

type grokOutput struct {
	Text             string          `json:"text"`
	StructuredOutput json.RawMessage `json:"structuredOutput"`
}

func parseGrokOutput(raw []byte) (Suggestion, error) {
	var out grokOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		return parseSuggestion(string(raw))
	}
	if len(bytes.TrimSpace(out.StructuredOutput)) > 0 && string(out.StructuredOutput) != "null" {
		sug, err := parseSuggestion(string(out.StructuredOutput))
		if err == nil {
			return sug, nil
		}
	}
	if strings.TrimSpace(out.Text) != "" {
		return parseSuggestion(out.Text)
	}
	return Suggestion{}, fmt.Errorf("grok CLI returned no command")
}

func runCommand(ctx context.Context, name string, args []string, env []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		if strings.Contains(strings.ToLower(msg), "login") || strings.Contains(strings.ToLower(msg), "auth") {
			return nil, fmt.Errorf("%s\nrun: grok login", msg)
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return stdout.Bytes(), nil
}

func grokChildEnv() []string {
	out := make([]string, 0, 16)
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		switch key {
		case "GROK_AGENT", "GROK_SESSION_ID":
			continue
		default:
			out = append(out, kv)
		}
	}
	return out
}
