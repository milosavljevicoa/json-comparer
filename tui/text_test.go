package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestFitWidth(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
		want  string
	}{
		{"fits exactly", "abcde", 5, "abcde"},
		{"cut", "abcdef", 5, "abcd…"},
		{"wide characters", "世界世界", 6, "世界…"},
		{"one cell", "abc", 1, "…"},
		{"empty", "", 5, ""},
		{"tab", "\ta", 10, "    a"},
		{"controls", "\x1b\x07\n\x7f\u009b", 10, "␛␇␊␡\uFFFD"},
		{"invalid UTF-8", "a\xff\xed\xa0\x80", 10, "a\uFFFD\uFFFD\uFFFD\uFFFD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fitWidth(tt.text, tt.width); got != tt.want {
				t.Errorf("fitWidth(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
			}
		})
	}
}

func TestFitWidthOfHugeLine(t *testing.T) {
	got := fitWidth(strings.Repeat("é", 5_000_000), 40)
	if lipgloss.Width(got) != 40 || !strings.HasSuffix(got, ellipsis) {
		t.Errorf("got %q", got)
	}
}
