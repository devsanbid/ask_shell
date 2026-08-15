package ai

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ask/internal/config"
	"ask/internal/host"
)

func TestTranslateSuccess(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("missing bearer token")
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), "docker") {
			t.Errorf("request body missing query: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"choices":[{"message":{"content":"{\"command\":\"docker images\",\"explanation\":\"Lists local Docker images.\",\"dangerous\":false,\"confidence\":0.99}"}}]
		}`)
	}))
	t.Cleanup(srv.Close)

	client := NewClient(config.Config{APIKey: "k", BaseURL: srv.URL, Model: "grok-4.6"}, srv.Client())
	got, err := client.Translate(context.Background(), "how to see all images in docker", host.Info{
		OS: "linux", Arch: "amd64", Shell: "/usr/bin/fish", Tools: []string{"docker"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Command != "docker images" {
		t.Fatalf("command = %q", got.Command)
	}
}

func TestTranslateAPIError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"Incorrect API key","code":"invalid_api_key"}}`)
	}))
	t.Cleanup(srv.Close)

	client := NewClient(config.Config{APIKey: "bad", BaseURL: srv.URL, Model: "grok-4.6"}, srv.Client())
	_, err := client.Translate(context.Background(), "uptime", host.Info{})
	if err == nil || !strings.Contains(err.Error(), "Incorrect API key") {
		t.Fatalf("error = %v", err)
	}
}
