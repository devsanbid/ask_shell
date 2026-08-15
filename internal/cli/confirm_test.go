package cli

import (
	"io"
	"strings"
	"testing"
)

func TestConfirm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		in        string
		dangerous bool
		want      bool
	}{
		{name: "yes short", in: "y\n", want: true},
		{name: "yes word", in: "yes\n", want: true},
		{name: "no default", in: "\n", want: false},
		{name: "no", in: "n\n", want: false},
		{name: "dangerous y is not enough", in: "y\n", dangerous: true, want: false},
		{name: "dangerous yes", in: "yes\n", dangerous: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := confirm(strings.NewReader(tt.in), io.Discard, tt.dangerous)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}
