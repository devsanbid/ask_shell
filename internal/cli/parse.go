package cli

import (
	"fmt"
	"strings"
	"time"
)

const defaultTimeout = 45 * time.Second

// Parse reads flags and the natural-language query from argv (no program name).
// Flags may appear before or after the question.
func Parse(args []string) (Options, error) {
	opts := Options{Timeout: defaultTimeout}
	var query []string

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			query = append(query, args[i+1:]...)
			break
		}

		flag, value, hasValue := splitFlag(arg)

		switch {
		case arg == "-h", arg == "--help":
			opts.ShowHelp = true
		case arg == "-v", arg == "--version":
			opts.ShowVersion = true
		case arg == "--print":
			opts.PrintOnly = true
		case arg == "-y", arg == "--yes":
			opts.Yes = true
		case arg == "--force":
			opts.Force = true
		case arg == "--context":
			opts.ShowContext = true
		case flag == "--model":
			v, err := takeValue("--model", value, hasValue, args, &i)
			if err != nil {
				return Options{}, err
			}
			opts.Model = v
		case flag == "--provider":
			v, err := takeValue("--provider", value, hasValue, args, &i)
			if err != nil {
				return Options{}, err
			}
			opts.Provider = strings.ToLower(strings.TrimSpace(v))
		case flag == "--timeout":
			v, err := takeValue("--timeout", value, hasValue, args, &i)
			if err != nil {
				return Options{}, err
			}
			d, err := time.ParseDuration(v)
			if err != nil || d <= 0 {
				return Options{}, fmt.Errorf("invalid --timeout %q (use 30s, 1m, ...)", v)
			}
			opts.Timeout = d
		case strings.HasPrefix(arg, "-") && arg != "-":
			return Options{}, fmt.Errorf("unknown flag %s", arg)
		default:
			query = append(query, arg)
		}
	}

	opts.Query = strings.TrimSpace(strings.Join(query, " "))
	return opts, nil
}

func splitFlag(arg string) (flag, value string, hasValue bool) {
	if !strings.HasPrefix(arg, "--") {
		return arg, "", false
	}
	name, val, ok := strings.Cut(arg, "=")
	return name, val, ok
}

func takeValue(name, inline string, hasInline bool, args []string, i *int) (string, error) {
	if hasInline {
		if strings.TrimSpace(inline) == "" {
			return "", fmt.Errorf("%s requires a value", name)
		}
		return inline, nil
	}
	if *i+1 >= len(args) {
		return "", fmt.Errorf("%s requires a value", name)
	}
	*i++
	return args[*i], nil
}
