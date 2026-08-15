package run

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Command runs command through the user's login shell so fish/bash syntax both work.
func Command(ctx context.Context, shell, command string, stdin io.Reader, stdout, stderr io.Writer) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return fmt.Errorf("empty command")
	}

	bin := resolveShell(shell)
	cmd := exec.CommandContext(ctx, bin, "-c", command)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = os.Environ()
	return cmd.Run()
}

func resolveShell(shell string) string {
	shell = strings.TrimSpace(shell)
	if shell == "" || shell == "unknown" {
		return "/bin/sh"
	}
	if filepath.IsAbs(shell) {
		return shell
	}
	if path, err := exec.LookPath(shell); err == nil {
		return path
	}
	return "/bin/sh"
}
