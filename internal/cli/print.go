package cli

import (
	"fmt"
	"io"

	"ask/internal/ai"
)

func writeSuggestion(w io.Writer, sug ai.Suggestion) {
	fmt.Fprintln(w, sug.Command)
	if sug.Explanation != "" {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "  %s\n", sug.Explanation)
	}
}

func writeCommandOnly(w io.Writer, sug ai.Suggestion) {
	fmt.Fprintln(w, sug.Command)
}
