package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"ask/internal/ai"
	"ask/internal/config"
	"ask/internal/host"
)

// Run is the CLI entrypoint. argv is os.Args[1:].
func Run(argv []string, stdout, stderr io.Writer) int {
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

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(stderr, "ask: %v\n", err)
		return 2
	}
	if opts.Model != "" {
		cfg.Model = opts.Model
	}

	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	sug, err := ai.NewClient(cfg, nil).Translate(ctx, opts.Query, info)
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

	if opts.PrintOnly || !isTerminal(os.Stdout) {
		writeCommandOnly(stdout, sug)
		return 0
	}

	writeSuggestion(stdout, sug)
	return 0
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
