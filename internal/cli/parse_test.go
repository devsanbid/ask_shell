package cli

import (
	"strings"
	"testing"
	"time"
)

func TestParseQueryAndFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		want    Options
		wantErr string
	}{
		{
			name: "quoted-style words",
			args: []string{"how", "to", "see", "all", "images", "in", "docker"},
			want: Options{Query: "how to see all images in docker", Timeout: defaultTimeout},
		},
		{
			name: "flags after query",
			args: []string{"list", "docker", "images", "--print", "--yes", "--force"},
			want: Options{Query: "list docker images", PrintOnly: true, Yes: true, Force: true, Timeout: defaultTimeout},
		},
		{
			name: "model equals form",
			args: []string{"--model=grok-4.6", "--provider", "grok", "disk", "usage"},
			want: Options{Query: "disk usage", Model: "grok-4.6", Provider: "grok", Timeout: defaultTimeout},
		},
		{
			name: "timeout next arg",
			args: []string{"--timeout", "90s", "uptime"},
			want: Options{Query: "uptime", Timeout: 90 * time.Second},
		},
		{
			name: "double dash stops flags",
			args: []string{"--", "--print", "is", "the", "query"},
			want: Options{Query: "--print is the query", Timeout: defaultTimeout},
		},
		{
			name:    "unknown flag",
			args:    []string{"--nope"},
			wantErr: "unknown flag --nope",
		},
		{
			name:    "bad timeout",
			args:    []string{"--timeout", "soon"},
			wantErr: `invalid --timeout "soon"`,
		},
		{
			name:    "missing model value",
			args:    []string{"--model"},
			wantErr: "--model requires a value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Parse(tt.args)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
