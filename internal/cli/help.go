package cli

import (
	"fmt"
	"io"

	"ask/internal/version"
)

const usage = `ask — turn plain English into a shell command

Usage:
  ask [flags] <question>

Examples:
  ask "how to see all images in docker"
  ask --print "list listening tcp ports"
  ask --yes "show git status"

Flags:
  -h, --help          show this help
  -v, --version       print version
      --print         print only the command (do not run)
  -y, --yes           run without asking (refused if dangerous)
      --force         allow --yes to run a dangerous command
      --context       print detected OS, shell, and tools
      --provider name auto, grok (CLI login), or api (XAI_API_KEY)
      --model name    model to use (default: grok-4.6)
      --timeout dur   request timeout (default: 45s)

Environment:
  ASK_PROVIDER        auto (default), grok, or api
  ASK_MODEL           default model if --model is omitted
  ASK_BASE_URL        API base URL (default: https://api.x.ai/v1)
  XAI_API_KEY         only needed for --provider api
`

func writeHelp(w io.Writer) {
	fmt.Fprint(w, usage)
}

func writeVersion(w io.Writer) {
	fmt.Fprintf(w, "ask %s\n", version.Version)
}
