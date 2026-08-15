package ai

import "testing"

func TestParseSuggestion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		raw     string
		want    Suggestion
		wantErr bool
	}{
		{
			name: "plain json",
			raw:  `{"command":"docker images","explanation":"Lists local images.","dangerous":false,"confidence":0.95}`,
			want: Suggestion{Command: "docker images", Explanation: "Lists local images.", Confidence: 0.95},
		},
		{
			name: "fenced with chatter",
			raw:  "Sure.\n```json\n{\"command\":\"git status\",\"explanation\":\"Show git status.\",\"dangerous\":false,\"confidence\":1}\n```\n",
			want: Suggestion{Command: "git status", Explanation: "Show git status.", Confidence: 1},
		},
		{
			name:    "no json",
			raw:     "run docker images",
			wantErr: true,
		},
		{
			name: "clamp confidence",
			raw:  `{"command":"ls","explanation":"list","dangerous":false,"confidence":9}`,
			want: Suggestion{Command: "ls", Explanation: "list", Confidence: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseSuggestion(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
