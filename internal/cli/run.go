package cli

import (
	"fmt"
	"io"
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

	if opts.Query == "" && !opts.ShowContext {
		writeHelp(stderr)
		return 2
	}

	fmt.Fprintf(stderr, "ask: translation is not wired yet\n")
	return 1
}
