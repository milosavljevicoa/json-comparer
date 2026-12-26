package tui

import (
	"strings"
	"testing"
)

func (app *testApp) wantHighlighted(part string) {
	app.Helper()
	const reverse = "\x1b[7m"
	for _, line := range strings.Split(app.model.View().Content, "\n") {
		if _, highlighted, found := strings.Cut(line, reverse); found && strings.Contains(highlighted, part) {
			return
		}
	}
	app.Errorf("%q is not highlighted:\n%s", part, app.screen())
}

func TestFindLine(t *testing.T) {
	lines := []string{"Red", "blue", "RED fox", "ÉCLAIR"}
	tests := []struct {
		query     string
		origin    int
		direction searchDirection
		want      int
		wantFound bool
	}{
		{"red", -1, forward, 0, true},
		{"red", 0, forward, 2, true},
		{"red", 2, forward, 0, true},
		{"red", 0, backward, 2, true},
		{"red", 3, backward, 2, true},
		{"blue", 1, forward, 1, true},
		{"blue", 1, backward, 1, true},
		{"éclair", 0, forward, 3, true},
		{"green", 0, forward, 0, false},
	}
	for _, tt := range tests {
		got, found := findLine(lines, tt.query, tt.origin, tt.direction)
		if got != tt.want || found != tt.wantFound {
			t.Errorf("findLine(%q, %d, %d) = %d, %v", tt.query, tt.origin, tt.direction, got, found)
		}
	}
	if _, found := findLine(nil, "x", 0, forward); found {
		t.Error("found a match in no lines")
	}
}

func TestSearchDocument(t *testing.T) {
	// Lines: 0 {, 1 "a": [, 2 "Hit", 3 ], 4 "b": {, 5 "hit": "two words", 6 }, 7 }
	const text = `{"a":["Hit"],"b":{"hit":"two words"}}`
	tests := []struct {
		keys       string
		wantCursor int
	}{
		{"/hit enter", 2},
		{"/hit enter n", 5},
		{"/hit enter nn", 2},
		{"/hit enter N", 5},
		{"/two space words enter", 5},
		{"/hitx backspace enter", 2},
		{"/ backspace hit enter", 2},
		{"/hit esc", 0},
		{"/ enter", 0},
		{"/hit enter / enter n", 5},
		{"zM/hit enter", 2},
		{"o/hit enter", 2},
	}
	for _, tt := range tests {
		t.Run(tt.keys, func(t *testing.T) {
			app := newTestAppWithDocuments(t, text, "2")
			if app.press(tt.keys) {
				t.Fatal("the app quit")
			}
			app.wantFocus(paneA)
			app.wantCursor(tt.wantCursor)
			app.wantFooter("? keys")
		})
	}
}

func TestSearchUnfoldsOnlyWhatHidesTheMatch(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"a":[1],"b":{"hit":2}}`, "2")
	app.press("jzcjzc /hit enter")
	app.wantScreen(`"a": […]`)
	app.wantHighlighted(`"hit": 2`)
}

func TestSearchInvalidDocument(t *testing.T) {
	app := newTestAppWithDocuments(t, strings.Repeat("x\n", 50)+"Needle\n"+strings.Repeat("x\n", 50)+"needle", "2")
	app.press("/needle enter")
	app.wantHighlighted("Needle")
	app.press("n")
	app.wantHighlighted("needle")
	app.press("N")
	app.wantHighlighted("Needle")
}

func TestSearchDifferences(t *testing.T) {
	cutValue := strings.Repeat("x", 200) + "tail"
	app := newTestAppWithDocuments(t, `{"first":1,"second":"`+cutValue+`","third":3}`, `{"first":10,"second":"","third":30}`)
	app.press("enter /TAIL enter")
	app.wantHighlighted("second")
	app.press("/b: space 30 enter")
	app.wantHighlighted("third")
	app.press("/value space mismatch enter")
	app.wantHighlighted("Value Mismatch (3)")
	app.wantFocus(paneDifferences)
}

func TestSearchMessages(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"a":1}`, "2")
	app.press("n")
	app.wantFooter("press / to search")
	app.press("/b")
	app.wantFooter("/b")
	app.press("enter")
	app.wantFooter("Not found: b")
	app.wantCursor(0)
	app.press("3n")
	app.wantFooter("Not found: b")
}

func TestTerminalPasteWhileTypingSearch(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"a":1,"key":2}`, "2")
	before := app.model.documents[paneA].text
	app.press("/")
	app.terminalPaste("key\rsecond line")
	app.wantFooter("/key")
	app.press("enter")
	app.wantCursor(2)
	app.wantText(paneA, before)
}
