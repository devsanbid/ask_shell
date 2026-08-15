package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"ask/internal/ai"
	"ask/internal/config"
	"ask/internal/host"
	"ask/internal/run"
	"ask/internal/safety"
)

// Run is the CLI entrypoint. argv is os.Args[1:].
func Run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := Parse(argv)
	if err != nil {
		fmt.Fprintf(stderr, "ask: %v\n", err)
		return 2
	}

	if opts.ShowHelp {
		writeHelp(stdout)
		return 0
	}
	if opts.ShowVersion {
		writeVersion(stdout)
		return 0
	}

	info := host.Detect()
	if opts.ShowContext {
		fmt.Fprintln(stdout, info.Summary())
		if opts.Query == "" {
			return 0
		}
	}

	if opts.Query == "" {
		writeHelp(stderr)
		return 2
	}

	cfg := config.Load()
	if opts.Model != "" {
		cfg.Model = opts.Model
	}
	if opts.Provider != "" {
		cfg.Provider = opts.Provider
	}

	translator, err := ai.NewTranslator(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "ask: %v\n", err)
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	sug, err := translator.Translate(ctx, opts.Query, info)
	if err != nil {
		fmt.Fprintf(stderr, "ask: %v\n", err)
		return 1
	}
	if sug.Command == "" {
		if sug.Explanation != "" {
			fmt.Fprintf(stderr, "ask: %s\n", sug.Explanation)
		} else {
			fmt.Fprintln(stderr, "ask: could not turn that into a command")
		}
		return 1
	}
	if !safety.LooksLikeCommand(sug.Command) {
		fmt.Fprintln(stderr, "ask: refused an invalid command from the model")
		return 1
	}
	if safety.IsDangerous(sug.Command) {
		sug.Dangerous = true
	}

	if opts.PrintOnly {
		writeCommandOnly(stdout, sug)
		return 0
	}

	interactive := isFileTerminal(stdin) && isFileTerminal(stdout)
	if !opts.Yes && !interactive {
		writeCommandOnly(stdout, sug)
		return 0
	}

	if opts.Yes {
		if sug.Dangerous && !opts.Force {
			fmt.Fprintln(stderr, "ask: refusing to run a dangerous command with --yes (pass --force to override)")
			return 3
		}
		fmt.Fprintf(stderr, "+ %s\n", sug.Command)
	} else {
		writeSuggestion(stdout, sug)
		if sug.Dangerous {
			fmt.Fprintln(stdout)
			fmt.Fprintln(stdout, "  warning: this command looks dangerous")
		}
		fmt.Fprintln(stdout)
		ok, err := confirm(stdin, stdout, sug.Dangerous)
		if err != nil {
			fmt.Fprintf(stderr, "ask: %v\n", err)
			return 1
		}
		if !ok {
			fmt.Fprintln(stderr, "ask: aborted")
			return 0
		}
	}

	if err := run.Command(context.Background(), info.Shell, sug.Command, stdin, stdout, stderr); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		fmt.Fprintf(stderr, "ask: %v\n", err)
		return 1
	}
	return 0
}

func isFileTerminal(v any) bool {
	f, ok := v.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
