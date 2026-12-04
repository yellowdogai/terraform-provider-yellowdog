package utils

import "testing"

func TestASCIILower(t *testing.T) {
	tests := map[string]struct {
		s    string
		want string
	}{
		"ASCII":     {s: "Alice@Example.COM", want: "alice@example.com"},
		"non-ASCII": {s: "KÉ", want: "KÉ"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := ASCIILower(tt.s); got != tt.want {
				t.Errorf("ASCIILower(%q) = %q, want %q", tt.s, got, tt.want)
			}
		})
	}
}
