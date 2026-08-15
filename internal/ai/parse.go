package ai

import (
	"encoding/json"
	"fmt"
	"strings"
)

func parseSuggestion(raw string) (Suggestion, error) {
	payload, err := extractJSON(raw)
	if err != nil {
		return Suggestion{}, err
	}

	var sug Suggestion
	if err := json.Unmarshal(payload, &sug); err != nil {
		return Suggestion{}, fmt.Errorf("decode model JSON: %w", err)
	}

	sug.Command = strings.TrimSpace(sug.Command)
	sug.Explanation = strings.TrimSpace(sug.Explanation)
	if sug.Confidence < 0 {
		sug.Confidence = 0
	}
	if sug.Confidence > 1 {
		sug.Confidence = 1
	}
	return sug, nil
}

func extractJSON(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)

	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end < start {
		return nil, fmt.Errorf("model did not return JSON")
	}
	return []byte(s[start : end+1]), nil
}
