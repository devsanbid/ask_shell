package host

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Info is the machine snapshot sent to the model so it can pick real commands.
type Info struct {
	OS      string
	Arch    string
	Shell   string
	User    string
	Home    string
	CWD     string
	Tools   []string
	Missing []string
}

// Detect inspects the current process environment.
func Detect() Info {
	info := Info{
		OS:    runtime.GOOS,
		Arch:  runtime.GOARCH,
		Shell: detectShell(),
		User:  os.Getenv("USER"),
		Home:  os.Getenv("HOME"),
	}
	if cwd, err := os.Getwd(); err == nil {
		info.CWD = cwd
	}

	seen := make([]string, 0, len(watchedTools))
	missing := make([]string, 0)
	for _, name := range watchedTools {
		if lookupTool(name) {
			seen = append(seen, name)
		} else {
			missing = append(missing, name)
		}
	}
	sort.Strings(seen)
	info.Tools = seen
	info.Missing = missing
	return info
}

func detectShell() string {
	if sh := os.Getenv("SHELL"); sh != "" {
		return sh
	}
	if shell := os.Getenv("0"); shell != "" {
		return shell
	}
	return "unknown"
}

func lookupTool(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// ShellName is the basename of the login shell (fish, bash, zsh).
func (i Info) ShellName() string {
	base := filepath.Base(i.Shell)
	if base == "" || base == "." {
		return "sh"
	}
	return base
}

// Summary is a compact block for --context and the model prompt.
func (i Info) Summary() string {
	var b strings.Builder
	b.WriteString("OS: ")
	b.WriteString(i.OS)
	b.WriteString("/")
	b.WriteString(i.Arch)
	b.WriteString("\nShell: ")
	b.WriteString(i.Shell)
	if i.User != "" {
		b.WriteString("\nUser: ")
		b.WriteString(i.User)
	}
	if i.CWD != "" {
		b.WriteString("\nCWD: ")
		b.WriteString(i.CWD)
	}
	b.WriteString("\nInstalled tools: ")
	if len(i.Tools) == 0 {
		b.WriteString("(none of the watched tools)")
	} else {
		b.WriteString(strings.Join(i.Tools, ", "))
	}
	return b.String()
}

// watchedTools are common commands the model must not invent.
// Keep this list conservative: presence/absence is more useful than size.
var watchedTools = []string{
	"apt", "brew", "bun", "cargo", "curl", "diff", "docker", "fd", "find",
	"fish", "git", "go", "grep", "gzip", "head", "htop", "ip", "jq", "kill",
	"kubectl", "less", "lsblk", "lsof", "make", "mise", "mount", "nerdctl",
	"node", "npm", "pacman", "ping", "pip", "pnpm", "podman", "ps", "python",
	"python3", "rg", "ripgrep", "sed", "ss", "ssh", "systemctl", "tar",
	"tmux", "top", "tree", "wget", "which", "yay", "yarn", "zsh",
}
