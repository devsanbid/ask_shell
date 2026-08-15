package safety

import (
	"regexp"
	"strings"
	"unicode"
)

// IsDangerous reports commands that are hard to undo. Heuristics win over the model.
func IsDangerous(command string) bool {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return false
	}
	folded := strings.ToLower(cmd)

	for _, re := range dangerousPatterns {
		if re.MatchString(folded) {
			return true
		}
	}
	return false
}

var dangerousPatterns = []*regexp.Regexp{
	regexp.MustCompile(`rm\s+(-[a-z]*r[a-z]*f|-[a-z]*f[a-z]*r)`),
	regexp.MustCompile(`rm\s+--no-preserve-root`),
	regexp.MustCompile(`\bmkfs(\.| )`),
	regexp.MustCompile(`\bwipefs\b`),
	regexp.MustCompile(`\bdd\s+.*\bof=/dev/`),
	regexp.MustCompile(`>\s*/dev/sd[a-z]`),
	regexp.MustCompile(`\b(shutdown|reboot|poweroff|halt)\b`),
	regexp.MustCompile(`chmod\s+-r\s+777\s+/`),
	regexp.MustCompile(`chown\s+-r\s+`),
	regexp.MustCompile(`(curl|wget)\b[^|&;]*\|\s*(ba)?sh\b`),
	regexp.MustCompile(`docker\s+system\s+prune`),
	regexp.MustCompile(`git\s+push\s+[^\n]*--force\b`),
	regexp.MustCompile(`git\s+push\s+[^\n]*\s-f\b`),
	regexp.MustCompile(`git\s+reset\s+--hard`),
	regexp.MustCompile(`git\s+clean\s+[^\n]*-f`),
	regexp.MustCompile(`drop\s+(table|database)\b`),
	regexp.MustCompile(`kill\s+-9\s+1\b`),
	regexp.MustCompile(`:\(\)\s*\{\s*:\s*\|\s*:\s*&`),
	regexp.MustCompile(`\bmkfs\.\w+`),
}

// LooksLikeCommand is a light sanity check before we exec.
func LooksLikeCommand(command string) bool {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return false
	}
	for _, r := range cmd {
		if unicode.IsControl(r) && r != '\t' && r != '\n' {
			return false
		}
	}
	return true
}
