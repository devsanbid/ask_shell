package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ask/internal/config"
	"ask/internal/host"
)

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *apiError `json:"error"`
}

type apiError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

func (e *apiError) String() string {
	if e == nil {
		return ""
	}
	if e.Code != "" {
		return fmt.Sprintf("%s (%s)", e.Message, e.Code)
	}
	return e.Message
}

// Client talks to the xAI OpenAI-compatible chat API.
type Client struct {
	cfg        config.Config
	httpClient *http.Client
}

func NewClient(cfg config.Config, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 45 * time.Second}
	}
	return &Client{cfg: cfg, httpClient: httpClient}
}

// Translate turns a natural-language request into a shell command.
func (c *Client) Translate(ctx context.Context, query string, info host.Info) (Suggestion, error) {
	body, err := json.Marshal(chatRequest{
		Model:       c.cfg.Model,
		Messages:    buildMessages(query, info),
		Temperature: 0.1,
		MaxTokens:   400,
	})
	if err != nil {
		return Suggestion{}, err
	}

	url := c.cfg.BaseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Suggestion{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Suggestion{}, fmt.Errorf("call xAI: %w", err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return Suggestion{}, fmt.Errorf("read xAI response: %w", err)
	}

	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Suggestion{}, fmt.Errorf("decode xAI response (HTTP %d): %w", res.StatusCode, err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return Suggestion{}, fmt.Errorf("xAI: %s", parsed.Error.String())
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Suggestion{}, fmt.Errorf("xAI HTTP %d: %s", res.StatusCode, summarizeBody(raw))
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return Suggestion{}, fmt.Errorf("xAI returned an empty suggestion")
	}
	return parseSuggestion(parsed.Choices[0].Message.Content)
}

func summarizeBody(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return "(empty body)"
	}
	if len(s) > 240 {
		return s[:240] + "..."
	}
	return s
}
