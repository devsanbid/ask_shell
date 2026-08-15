package host

import (
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestDetectFillsRequiredFields(t *testing.T) {
	t.Parallel()

	info := Detect()
	if info.OS != runtime.GOOS {
		t.Fatalf("OS = %q, want %q", info.OS, runtime.GOOS)
	}
	if info.Arch != runtime.GOARCH {
		t.Fatalf("Arch = %q, want %q", info.Arch, runtime.GOARCH)
	}
	if info.Shell == "" {
		t.Fatal("Shell is empty")
	}
	if info.CWD == "" {
		t.Fatal("CWD is empty")
	}
	if !slices.IsSorted(info.Tools) {
		t.Fatalf("Tools is not sorted: %v", info.Tools)
	}
}

func TestSummaryIncludesOSAndTools(t *testing.T) {
	t.Parallel()

	info := Info{
		OS:    "linux",
		Arch:  "amd64",
		Shell: "/usr/bin/fish",
		User:  "sanbid",
		CWD:   "/tmp",
		Tools: []string{"docker", "git"},
	}
	got := info.Summary()
	for _, want := range []string{"linux/amd64", "/usr/bin/fish", "docker, git", "sanbid"} {
		if !strings.Contains(got, want) {
			t.Fatalf("summary missing %q:\n%s", want, got)
		}
	}
}

func TestShellName(t *testing.T) {
	t.Parallel()

	if got := (Info{Shell: "/usr/bin/fish"}).ShellName(); got != "fish" {
		t.Fatalf("ShellName = %q", got)
	}
}
