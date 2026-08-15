package run

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCommandEcho(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	err := Command(context.Background(), "/bin/sh", "printf hello", nil, &stdout, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "hello" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestCommandEmpty(t *testing.T) {
	t.Parallel()

	err := Command(context.Background(), "/bin/sh", "  ", nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("error = %v", err)
	}
}

func TestResolveShellFallback(t *testing.T) {
	t.Parallel()

	if got := resolveShell(""); got != "/bin/sh" {
		t.Fatalf("got %q", got)
	}
	if got := resolveShell("/usr/bin/fish"); got != "/usr/bin/fish" {
		t.Fatalf("got %q", got)
	}
}
