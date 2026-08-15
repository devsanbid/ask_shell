package cli

import "time"

// Options is the parsed command line for one invocation.
type Options struct {
	Query    string
	Model    string
	Provider string
	Timeout  time.Duration

	PrintOnly   bool
	Yes         bool
	Force       bool
	ShowContext bool
	ShowVersion bool
	ShowHelp    bool
}
