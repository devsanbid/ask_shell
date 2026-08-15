package ai

import (
	"strings"

	"ask/internal/host"
)

const systemPrompt = `You convert a user's plain-English request into one real shell command.

Return ONLY JSON with this exact shape:
{"command":"...","explanation":"...","dangerous":false,"confidence":0.0}

Rules:
- command is the exact command to run. No markdown. No comments.
- Prefer a single command. Use && only when two steps are required.
- Match the host OS, shell, and installed tools. Never invent a tool that is not installed.
- Prefer the simplest correct command (e.g. "docker images" not a long pipeline).
- explanation is one short sentence.
- confidence is 0 to 1.
- dangerous is true for deletes, disk wipes, recursive chmod/chown, force-push, prune, piping curl/wget to a shell, shutdown/reboot, or anything hard to undo.
- If the request is not a command-line task, or a required value is missing, set command to "" and explain why.
- If you must use a placeholder, use a clear token like IMAGE_ID, never angle brackets in a way that would break the shell.
- Do not wrap the JSON in markdown.`

func userPrompt(query string, info host.Info) string {
	var b strings.Builder
	b.WriteString("Host:\n")
	b.WriteString(info.Summary())
	b.WriteString("\n\nRequest:\n")
	b.WriteString(strings.TrimSpace(query))
	return b.String()
}

func buildMessages(query string, info host.Info) []message {
	return []message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt(query, info)},
	}
}
