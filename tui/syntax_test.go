package tui

import (
	"strings"
	"testing"
)

func TestColorizeJSON(t *testing.T) {
	key, str, number, keyword := tokenStyles[0].Render, tokenStyles[1].Render, tokenStyles[2].Render, tokenStyles[3].Render
	tests := []struct{ line, want string }{
		{`  "a": "b",`, `  ` + key(`"a"`) + `: ` + str(`"b"`) + `,`},
		{`"a" :-1.5e+3`, key(`"a"`) + ` :` + number(`-1.5e+3`)},
		{`[true,null]`, `[` + keyword(`true`) + `,` + keyword(`null`) + `]`},
		{`"a\"b: 1": false`, key(`"a\"b: 1"`) + `: ` + keyword(`false`)},
		{`"x: true 12",`, str(`"x: true 12"`) + `,`},
		{`"a": "cut…`, key(`"a"`) + `: ` + str(`"cut…`)},
		{`"cut\…`, str(`"cut\…`)},
		{`"a": {…},`, key(`"a"`) + `: {…},`},
		{`nullable x12`, `nullable x12`},
		{``, ``},
	}
	for _, tt := range tests {
		if got := colorizeJSON(tt.line); got != tt.want {
			t.Errorf("colorizeJSON(%q) = %q, want %q", tt.line, got, tt.want)
		}
	}
}

func TestDocumentsAreColorized(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"valid":1}`, `{"invalid":2`)
	content := app.model.View().Content
	for _, want := range []string{tokenStyles[0].Render(`"valid"`), tokenStyles[0].Render(`"invalid"`)} {
		if !strings.Contains(content, want) {
			t.Errorf("screen does not contain %q", want)
		}
	}
}
