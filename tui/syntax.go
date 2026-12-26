package tui

import (
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
)

// jsonToken has one group per entry of tokenStyles. The closing quote is
// optional because a line can be cut inside a string.
var jsonToken = regexp.MustCompile(
	`("(?:[^"\\]|\\.)*")\s*:` +
		`|("(?:[^"\\]|\\.)*"?)` +
		`|(-?\b\d[\d.eE+-]*)` +
		`|(\b(?:true|false|null)\b)`)

var tokenStyles = []lipgloss.Style{
	lipgloss.NewStyle().Foreground(lipgloss.Color("12")), // key
	lipgloss.NewStyle().Foreground(lipgloss.Color("10")), // string
	lipgloss.NewStyle().Foreground(lipgloss.Color("11")), // number
	lipgloss.NewStyle().Foreground(lipgloss.Color("13")), // true, false, null
}

// colorizeJSON colours the tokens of one line, which need not be valid JSON.
func colorizeJSON(line string) string {
	var b strings.Builder
	written := 0
	for _, groups := range jsonToken.FindAllStringSubmatchIndex(line, -1) {
		for i, style := range tokenStyles {
			start, end := groups[2*(i+1)], groups[2*(i+1)+1]
			if start < 0 {
				continue
			}
			b.WriteString(line[written:start])
			b.WriteString(style.Render(line[start:end]))
			written = end
		}
	}
	b.WriteString(line[written:])
	return b.String()
}
