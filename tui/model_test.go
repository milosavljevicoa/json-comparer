package tui

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	testWidth  = 100
	testHeight = 30
)

// testApp drives a model with key presses, a fake editor and a fake clipboard.
type testApp struct {
	*testing.T
	model *model

	clipboard    string
	clipboardErr error

	editorOpened []string // texts the editor was opened with
	editorSaves  func(text string) (string, error)
}

func newTestApp(t *testing.T) *testApp {
	app := &testApp{T: t}
	app.editorSaves = func(text string) (string, error) { return text, nil }
	openEditor := func(text string, done func(string, error) tea.Msg) tea.Cmd {
		app.editorOpened = append(app.editorOpened, text)
		return func() tea.Msg { return done(app.editorSaves(text)) }
	}
	app.model = newModel(openEditor, func() (string, error) { return app.clipboard, app.clipboardErr })
	app.resize(testWidth, testHeight)
	return app
}

func newTestAppWithDocuments(t *testing.T, a, b string) *testApp {
	app := newTestApp(t)
	app.press("1")
	app.terminalPaste(a)
	app.press("2")
	app.terminalPaste(b)
	app.press("1")
	return app
}

func (app *testApp) resize(width, height int) {
	app.model.Update(tea.WindowSizeMsg{Width: width, Height: height})
}

func (app *testApp) terminalPaste(text string) {
	app.model.Update(tea.PasteMsg{Content: text})
}

var specialKeys = map[string]tea.KeyPressMsg{
	"enter":     {Code: tea.KeyEnter},
	"esc":       {Code: tea.KeyEscape},
	"ctrl+c":    {Code: 'c', Mod: tea.ModCtrl},
	"backspace": {Code: tea.KeyBackspace},
	"ctrl+d":    {Code: 'd', Mod: tea.ModCtrl},
	"ctrl+u":    {Code: 'u', Mod: tea.ModCtrl},
	"space":     {Code: tea.KeySpace, Text: " "},
}

// press sends keys separated by spaces. A word that is not a special key is
// sent character by character. It reports whether the app asked to quit.
func (app *testApp) press(keys string) (quit bool) {
	for _, word := range strings.Fields(keys) {
		if special, exists := specialKeys[word]; exists {
			quit = app.send(special) || quit
			continue
		}
		for _, r := range word {
			quit = app.send(tea.KeyPressMsg{Code: r, Text: string(r)}) || quit
		}
	}
	return quit
}

func (app *testApp) send(msg tea.Msg) (quit bool) {
	_, cmd := app.model.Update(msg)
	if cmd == nil {
		return false
	}
	result := cmd()
	if _, isQuit := result.(tea.QuitMsg); isQuit {
		return true
	}
	return app.send(result)
}

func (app *testApp) edit(saved string) {
	app.editorSaves = func(string) (string, error) { return saved, nil }
	app.press("e")
}

var stylePattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

func (app *testApp) screen() string {
	return stylePattern.ReplaceAllString(app.model.View().Content, "")
}

func (app *testApp) screenLines() []string {
	return strings.Split(app.screen(), "\n")
}

func (app *testApp) footer() string {
	lines := app.screenLines()
	return lines[len(lines)-1]
}

func (app *testApp) wantScreen(parts ...string) {
	app.Helper()
	screen := app.screen()
	for _, part := range parts {
		if !strings.Contains(screen, part) {
			app.Errorf("screen does not contain %q:\n%s", part, screen)
		}
	}
}

func (app *testApp) wantNotOnScreen(part string) {
	app.Helper()
	if screen := app.screen(); strings.Contains(screen, part) {
		app.Errorf("screen contains %q:\n%s", part, screen)
	}
}

func (app *testApp) wantFooter(part string) {
	app.Helper()
	if footer := app.footer(); !strings.Contains(footer, part) {
		app.Errorf("footer = %q, want it to contain %q", footer, part)
	}
}

func (app *testApp) wantText(p pane, want string) {
	app.Helper()
	if got := app.model.documents[p].text; got != want {
		app.Errorf("text of pane %d = %q, want %q", p.number(), got, want)
	}
}

func (app *testApp) wantCursor(want int) {
	app.Helper()
	if got := app.model.documents[app.model.focus].view.Cursor(); got != want {
		app.Errorf("cursor = %d, want %d", got, want)
	}
}

func (app *testApp) wantFocus(want pane) {
	app.Helper()
	if app.model.focus != want {
		app.Errorf("focused pane = %d, want %d", app.model.focus.number(), want.number())
	}
}

func numberArray(count int) string {
	return "[" + strings.Repeat("7,", count-1) + "7]"
}

func TestStartScreen(t *testing.T) {
	app := newTestApp(t)
	app.wantFocus(paneA)
	app.wantScreen("┏━ 1 Document A", "╭─ 2 Document B", "╭─ 3 Differences")
	if got := strings.Count(app.screen(), emptyDocumentHint); got != 2 {
		t.Errorf("empty hint shown %d times, want 2", got)
	}
	app.wantFooter("e edit")
	if !app.model.View().AltScreen {
		t.Error("the app does not use the alternate screen")
	}
}

func TestLayoutFillsTerminal(t *testing.T) {
	long := `{"key":"` + strings.Repeat("wide 世界 ", 200) + `"}`
	for _, terminal := range []size{{60, 15}, {61, 16}, {101, 31}, {250, 80}} {
		for _, keys := range []string{"1", "2", "3", "1o", "3o", "?"} {
			t.Run(fmt.Sprintf("%dx%d_%s", terminal.width, terminal.height, keys), func(t *testing.T) {
				app := newTestAppWithDocuments(t, long, numberArray(500))
				app.press("enter")
				app.resize(terminal.width, terminal.height)
				app.press(keys)

				lines := app.screenLines()
				if len(lines) != terminal.height {
					t.Fatalf("screen has %d rows, want %d", len(lines), terminal.height)
				}
				for i, line := range lines[:len(lines)-1] {
					if got := lipgloss.Width(line); got != terminal.width {
						t.Errorf("row %d is %d cells wide, want %d: %q", i, got, terminal.width, line)
					}
				}
				if got := lipgloss.Width(app.footer()); got > terminal.width {
					t.Errorf("footer is %d cells wide", got)
				}
			})
		}
	}
}

func TestPaneProportions(t *testing.T) {
	app := newTestApp(t)
	app.resize(100, 51)
	want := map[pane]size{paneA: {50, 30}, paneB: {50, 30}, paneDifferences: {100, 20}}
	for p, wantSize := range want {
		if got := app.model.paneSize(p); got != wantSize {
			t.Errorf("size of pane %d = %v, want %v", p.number(), got, wantSize)
		}
	}
}

func TestLongLinesAreCut(t *testing.T) {
	app := newTestAppWithDocuments(t, `"`+strings.Repeat("x", 500)+`"`, "not json "+strings.Repeat("y", 500))
	app.wantScreen("xxx…", "yyy…")
}

func TestTooSmallTerminal(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"a":1}`, `{"b":2}`)
	before := app.screen()
	for _, terminal := range []size{{59, 30}, {60, 14}, {1, 1}, {0, 0}} {
		app.resize(terminal.width, terminal.height)
		if got := app.screen(); got != tooSmallText {
			t.Errorf("screen at %v = %q", terminal, got)
		}
		app.press("2so")
	}
	app.resize(testWidth, testHeight)
	if got := app.screen(); got != before {
		t.Errorf("screen changed after enlarging:\n%s\nwant:\n%s", got, before)
	}
	app.resize(10, 5)
	if !app.press("ctrl+c") {
		t.Error("Ctrl+C did not quit in a small terminal")
	}
}

func TestFocusAndZoom(t *testing.T) {
	app := newTestApp(t)
	for i, key := range []string{"1", "2", "3"} {
		app.press(key)
		app.wantFocus(pane(i))
		app.wantScreen("━ " + key + " D")
	}

	app.press("2o")
	app.wantScreen("2 Document B")
	app.wantNotOnScreen("1 Document A")
	app.press("1")
	app.wantScreen("1 Document A")
	app.wantNotOnScreen("2 Document B")

	app.press("esc")
	for _, key := range []string{"o", "q", "esc"} {
		app.press("o")
		if !app.model.zoomed {
			t.Fatal("o did not zoom")
		}
		if app.press(key) {
			t.Errorf("%s quit the app while zoomed", key)
		}
		app.wantScreen("1 Document A", "2 Document B", "3 Differences")
	}
}

func TestHelp(t *testing.T) {
	t.Run("lists every key and closes to the same screen", func(t *testing.T) {
		for _, layoutKeys := range []string{"2", "2o", "3"} {
			for _, closeKey := range []string{"?", "q", "esc"} {
				app := newTestAppWithDocuments(t, "1", "2")
				app.press(layoutKeys)
				before := app.screen()
				app.press("?")
				for _, group := range keyHelpGroups {
					app.wantScreen(group.heading)
					for _, key := range group.keys {
						app.wantScreen(key.keys, key.description)
					}
				}
				app.wantNotOnScreen("Document A")
				if app.press(closeKey) {
					t.Errorf("%s quit the app", closeKey)
				}
				if got := app.screen(); got != before {
					t.Errorf("screen changed after closing with %s:\n%s", closeKey, got)
				}
			}
		}
	})
	t.Run("scrolls in the smallest terminal", func(t *testing.T) {
		app := newTestApp(t)
		app.resize(minWidth, minHeight)
		app.wantFooter("? keys")
		app.press("?")
		app.wantNotOnScreen("Unfold or fold all")
		app.press("G")
		app.wantScreen("Unfold or fold all")
		app.press("??")
		app.wantScreen("Open or close this list")
		for _, line := range helpLines() {
			if got := lipgloss.Width(line); got > minWidth-borderSize {
				t.Errorf("line is %d cells wide: %q", got, line)
			}
		}
	})
	t.Run("other keys and pastes do nothing", func(t *testing.T) {
		app := newTestAppWithDocuments(t, `{"b":1,"a":2}`, "2")
		app.clipboard = "3"
		before := app.screen()
		app.press("?")
		app.press("epso2 enter")
		app.terminalPaste("3")
		app.press("?")
		if got := app.screen(); got != before {
			t.Errorf("screen changed:\n%s", got)
		}
		if len(app.editorOpened) > 0 {
			t.Error("e opened the editor")
		}
	})
}

func TestQuit(t *testing.T) {
	t.Run("empty documents quit at once", func(t *testing.T) {
		if !newTestApp(t).press("q") {
			t.Error("q did not quit")
		}
	})
	t.Run("content asks first", func(t *testing.T) {
		app := newTestApp(t)
		app.press("2")
		app.terminalPaste("invalid")
		if app.press("q") {
			t.Fatal("q quit without asking")
		}
		app.wantFooter("Quit? y/n")
		if app.press("n") {
			t.Fatal("n quit")
		}
		app.wantFooter("e edit")
		if !app.press("qy") {
			t.Error("y did not quit")
		}
	})
	t.Run("ctrl+c quits from every state", func(t *testing.T) {
		for _, keys := range []string{"", "o", "[", "z", "3", "q", "?", "/"} {
			app := newTestAppWithDocuments(t, "1", "2")
			app.press(keys)
			if !app.press("ctrl+c") {
				t.Errorf("Ctrl+C did not quit after %q", keys)
			}
		}
	})
}

func TestEdit(t *testing.T) {
	t.Run("saved text replaces the document", func(t *testing.T) {
		app := newTestApp(t)
		app.press("2")
		app.edit(`{"b":1.0,"a":[]}` + "\n")
		app.wantText(paneB, "{\n  \"b\": 1.0,\n  \"a\": []\n}")
		app.wantText(paneA, "")
		app.wantScreen(`"b": 1.0,`)

		app.press("e")
		if got, want := app.editorOpened[1], "{\n  \"b\": 1.0,\n  \"a\": []\n}"; got != want {
			t.Errorf("editor opened with %q, want %q", got, want)
		}
	})
	t.Run("saving empty text empties the document", func(t *testing.T) {
		for _, saved := range []string{"", "\n"} {
			app := newTestAppWithDocuments(t, "1", "2")
			app.edit(saved)
			app.wantText(paneA, "")
			app.wantScreen(emptyDocumentHint)
		}
	})
	t.Run("editor error leaves the document unchanged", func(t *testing.T) {
		app := newTestAppWithDocuments(t, "1", "2")
		app.editorSaves = func(string) (string, error) { return "", errors.New("exit status 1") }
		app.press("e")
		app.wantText(paneA, "1")
		app.wantFooter("exit status 1")
		app.press("j")
		app.wantFooter("e edit")
	})
}

func TestPaste(t *testing.T) {
	t.Run("clipboard", func(t *testing.T) {
		app := newTestAppWithDocuments(t, "1", "2")
		app.clipboard = `{"z":1e5}`
		app.press("p")
		app.wantText(paneA, "{\n  \"z\": 1e5\n}")
		app.wantText(paneB, "2")
	})
	t.Run("clipboard problems leave the document unchanged", func(t *testing.T) {
		app := newTestAppWithDocuments(t, "1", "2")
		app.press("p")
		app.wantFooter("clipboard is empty")
		app.clipboardErr = errors.New("no clipboard tool")
		app.press("p")
		app.wantFooter("no clipboard tool")
		app.wantText(paneA, "1")
	})
	t.Run("terminal paste", func(t *testing.T) {
		app := newTestAppWithDocuments(t, "1", "2")
		app.press("z")
		app.terminalPaste("{\r\"q\": 1,\r\n  oops")
		app.wantText(paneA, "{\n\"q\": 1,\n  oops")
		app.wantScreen("line 3, column 3")
		app.terminalPaste("")
		app.wantFooter("clipboard is empty")
		app.wantText(paneA, "{\n\"q\": 1,\n  oops")
	})
}

func TestInvalidDocument(t *testing.T) {
	text := "{\n" + strings.Repeat("  \"a\":   1,\n", 50) + "  last"
	app := newTestAppWithDocuments(t, text, "")
	app.wantText(paneA, text)
	app.wantScreen("Invalid JSON: line 3, column 3: duplicate key", `"a":   1,`)
	app.wantNotOnScreen("last")

	app.press("s]o[p zM za")
	app.wantText(paneA, text)
	if top := app.model.documents[paneA].scroll.top; top != 0 {
		t.Errorf("structural keys scrolled to %d", top)
	}

	app.press("G")
	app.wantScreen("  last", "Invalid JSON")
	atBottom := app.model.documents[paneA].scroll.top
	app.press("jk")
	if got := app.model.documents[paneA].scroll.top; got != atBottom-1 {
		t.Errorf("top after j and k at the bottom = %d, want %d", got, atBottom-1)
	}
	app.press("gk")
	if got := app.model.documents[paneA].scroll.top; got != 0 {
		t.Errorf("top after g = %d, want 0", got)
	}

	app.press("e")
	if got := app.editorOpened[0]; got != text {
		t.Errorf("editor opened with %q, want the exact text", got)
	}
	app.wantText(paneA, text)
}

func TestSort(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"b":[{"d":1,"c":2}],"a":0}`, "2")
	sorted := "{\n  \"a\": 0,\n  \"b\": [\n    {\n      \"c\": 2,\n      \"d\": 1\n    }\n  ]\n}"
	app.press("s")
	app.wantText(paneA, sorted)
	app.press("e")
	if got := app.editorOpened[0]; got != sorted {
		t.Errorf("editor opened with %q, want the sorted text", got)
	}
}

func TestFoldsResetWhenDocumentChanges(t *testing.T) {
	changes := map[string]func(*testApp){
		"edit":  func(app *testApp) { app.edit(`[[1],2,3]`) },
		"paste": func(app *testApp) { app.terminalPaste(`[[1],2,3]`) },
		"sort":  func(app *testApp) { app.press("s") },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			app := newTestAppWithDocuments(t, `[[1],2]`, "2")
			app.press("zM")
			app.wantScreen("[…]")
			change(app)
			app.wantNotOnScreen("[…]")
		})
	}
}

func TestNavigation(t *testing.T) {
	// Lines: 0 {, 1 "a": [, 2 1, 3 ], 4 "b": {, 5 "c": {}, 6 }, 7 "d": 0, 8 }
	const text = `{"a":[1],"b":{"c":{}},"d":0}`
	tests := []struct {
		keys       string
		wantCursor int
	}{
		{"j", 1}, {"jjk", 1}, {"k", 0}, {"G", 8}, {"Gg", 0},
		{"]o", 1}, {"]o]o", 4}, {"]o]o]o", 5}, {"G[o", 5}, {"G[o[o", 4},
		{"j]s", 4}, {"j]s]s", 7}, {"j]s]s[s", 4}, {"jj[p", 1}, {"jj[p[p", 0},
		{"jzcj", 2}, {"jzaj", 2}, {"jzazajj", 3}, {"jzczojj", 3}, {"jjjzc", 1}, {"jjzc", 1}, {"jjza", 1},
		{"jzMG", 0}, {"zMzRG", 8},
		{"[x", 0}, {"[j", 0}, {"]3", 0}, {"zq", 0}, {"z esc j", 1}, {"[[j", 1}, {"[]oj", 1},
	}
	for _, tt := range tests {
		t.Run(tt.keys, func(t *testing.T) {
			app := newTestAppWithDocuments(t, text, "2")
			if app.press(tt.keys) {
				t.Fatal("the app quit")
			}
			app.wantFocus(paneA)
			app.wantCursor(tt.wantCursor)
		})
	}
}

func TestSequencesNeverZoomOrLeaveZoom(t *testing.T) {
	app := newTestAppWithDocuments(t, `[[1]]`, "invalid")
	for _, focusKey := range []string{"1", "2", "3"} {
		app.press(focusKey + "zo]o[o")
		if app.model.zoomed {
			t.Errorf("a sequence zoomed pane %s", focusKey)
		}
	}
	app.press("1o z esc [q")
	if !app.model.zoomed {
		t.Error("a cancelled sequence left zoom")
	}
}

func TestCursorStaysVisible(t *testing.T) {
	app := newTestAppWithDocuments(t, numberArray(200), "2")
	cursorIsVisible := func(after string) {
		t.Helper()
		document := &app.model.documents[paneA]
		first, end := document.scroll.visibleRange(document.view.Len(), app.model.paneSize(paneA).contentHeight())
		if cursor := document.view.Cursor(); cursor < first || cursor >= end {
			t.Errorf("after %s: cursor %d is outside lines %d to %d", after, cursor, first, end)
		}
	}
	for _, keys := range []string{"G", "kkkkkkkkkkkkkkkkkkkkkkkkkkkk", "o", "esc", "[p", "G", "zc", "zo"} {
		app.press(keys)
		cursorIsVisible(keys)
	}
	app.press("G")
	app.resize(60, 15)
	cursorIsVisible("shrinking")
	app.resize(200, 100)
	cursorIsVisible("enlarging")
	if got, want := app.model.documents[paneA].scroll.top, 202-app.model.paneSize(paneA).contentHeight(); got != want {
		t.Errorf("top after enlarging = %d, want %d", got, want)
	}
}

func TestHalfPageScrolling(t *testing.T) {
	const lineCount = 202
	type position struct{ top, cursor int }

	t.Run("valid document", func(t *testing.T) {
		app := newTestAppWithDocuments(t, numberArray(lineCount-2), "2")
		height := app.model.paneSize(paneA).contentHeight()
		half := height / 2
		tests := []struct {
			keys string
			want position
		}{
			{"jj ctrl+d", position{half, half + 2}},
			{"ctrl+d", position{2 * half, 2*half + 2}},
			{"ctrl+u", position{half, half + 2}},
			{"ctrl+u ctrl+u", position{0, 0}},
			{"G ctrl+d", position{lineCount - height, lineCount - 1}},
			{"g z ctrl+d", position{0, 0}},
		}
		for _, tt := range tests {
			app.press(tt.keys)
			document := app.model.documents[paneA]
			if got := (position{document.scroll.top, document.view.Cursor()}); got != tt.want {
				t.Errorf("after %s: %+v, want %+v", tt.keys, got, tt.want)
			}
		}
	})
	t.Run("panes without a cursor", func(t *testing.T) {
		app := newTestAppWithDocuments(t, strings.Repeat("x\n", lineCount), numberArray(lineCount))
		app.press("ctrl+d")
		if got, want := app.model.documents[paneA].scroll.top, app.model.paneSize(paneA).contentHeight()/2; got != want {
			t.Errorf("top of the invalid document = %d, want %d", got, want)
		}

		app.terminalPaste("[]")
		app.press("enter ctrl+d")
		if got, want := app.model.differences.scroll.top, app.model.paneSize(paneDifferences).contentHeight()/2; got != want {
			t.Errorf("top of the differences = %d, want %d", got, want)
		}
		app.press("ctrl+u")
		if got := app.model.differences.scroll.top; got != 0 {
			t.Errorf("top of the differences after ctrl+u = %d, want 0", got)
		}
	})
	t.Run("key list", func(t *testing.T) {
		app := newTestApp(t)
		app.resize(minWidth, minHeight)
		app.press("? ctrl+d")
		if got, want := app.model.helpScroll.top, app.model.helpSize().contentHeight()/2; got != want {
			t.Errorf("top = %d, want %d", got, want)
		}
	})
}

func TestCompare(t *testing.T) {
	const (
		a = `{"value":1,"type":1,"onlyA":null,"list":[1],"extra":[1,2]}`
		b = `{"value":2,"type":"1","onlyB":true,"list":[9],"extra":[1]}`
	)
	for _, focusKey := range []string{"1", "2", "3"} {
		app := newTestAppWithDocuments(t, a, b)
		app.resize(100, 60)
		app.press(focusKey + " enter")
		app.wantFocus(paneDifferences)

		screen := app.screen()
		position := 0
		for _, part := range []string{
			"Missing in B (2)", "onlyA", "A: null", "B: (absent)", "extra[1]",
			"Missing in A (1)", "onlyB", "A: (absent)", "B: true",
			"Type Mismatch (1)", "type", "A: 1", `B: "1"`,
			"Value Mismatch (1)", "value", "A: 1", "B: 2",
			"Array Mismatch (1)", "list[0]", "A: 1", "B: 9",
		} {
			offset := strings.Index(screen[position:], part)
			if offset < 0 {
				t.Fatalf("%q is missing or out of order:\n%s", part, screen)
			}
			position += offset + len(part)
		}
	}
}

func TestCompareGroupsHaveDistinctColours(t *testing.T) {
	seen := map[string]string{}
	for _, group := range diffGroups {
		rendered := group.style.Render("x")
		if other, exists := seen[rendered]; exists || rendered == "x" {
			t.Errorf("%s has no colour of its own (same as %q)", group.label, other)
		}
		seen[rendered] = group.label
	}
}

func TestCompareWhileZoomed(t *testing.T) {
	app := newTestAppWithDocuments(t, "1", "2")
	app.press("o enter")
	app.wantScreen("3 Differences", "(root)", "Value Mismatch")
	app.wantNotOnScreen("Document A")
	app.wantNotOnScreen("Missing in")
}

func TestCompareWithoutDifferences(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"a":1,"b":2}`, `{"b":2.0,"a":1}`)
	app.wantNotOnScreen(noDifferencesText)
	app.press("enter")
	app.wantScreen("No differences found.")
}

func TestCompareNeedsTwoValidDocuments(t *testing.T) {
	tests := []struct {
		a, b       string
		wantFooter string
	}{
		{"", "", "pane 1 is empty, pane 2 is empty"},
		{"{", "1", "pane 1 is invalid"},
		{"1", "{", "pane 2 is invalid"},
		{"{", "", "pane 1 is invalid, pane 2 is empty"},
	}
	for _, tt := range tests {
		app := newTestAppWithDocuments(t, tt.a, tt.b)
		app.press("2 enter")
		app.wantFocus(paneB)
		app.wantFooter("Cannot compare: " + tt.wantFooter)
		if app.model.differences.compared {
			t.Error("a comparison ran")
		}
	}
}

func TestOutdatedDifferences(t *testing.T) {
	const mark = "outdated, press Enter"
	tests := []struct {
		name     string
		change   func(*testApp)
		wantMark bool
	}{
		{"edit", func(app *testApp) { app.edit("[3]") }, true},
		{"edit to invalid", func(app *testApp) { app.edit("[3") }, true},
		{"terminal paste", func(app *testApp) { app.terminalPaste("[3]") }, true},
		{"clipboard paste", func(app *testApp) { app.clipboard = "[3]"; app.press("p") }, true},
		{"editor closed without a change", func(app *testApp) { app.press("e") }, false},
		{"editor added a final newline", func(app *testApp) { app.edit(app.model.documents[paneA].text + "\n") }, false},
		{"editor failed", func(app *testApp) {
			app.editorSaves = func(string) (string, error) { return "[3]", errors.New("failed") }
			app.press("e")
		}, false},
		{"sort", func(app *testApp) { app.press("s") }, false},
		{"sort, then close the editor", func(app *testApp) { app.press("se") }, false},
		{"fold", func(app *testApp) { app.press("zM") }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestAppWithDocuments(t, `{"b":1,"a":2}`, `{"b":5,"a":2}`)
			app.press("enter 1")
			app.wantNotOnScreen(mark)
			tt.change(app)
			app.wantScreen("Value Mismatch (1)", "B: 5")
			if got := strings.Contains(app.screen(), mark); got != tt.wantMark {
				t.Errorf("marked outdated = %v, want %v", got, tt.wantMark)
			}
		})
	}

	t.Run("a new comparison clears the mark", func(t *testing.T) {
		app := newTestAppWithDocuments(t, "1", "2")
		app.press("enter 1")
		app.terminalPaste("3")
		app.wantScreen(mark)
		app.press("enter")
		app.wantNotOnScreen(mark)
	})
}

func TestSortKeepsShownDifferences(t *testing.T) {
	app := newTestAppWithDocuments(t, `{"x":{"b":1,"a":2}}`, `{"y":{"d":3,"c":4}}`)
	app.press("enter 1s2s3")
	app.wantText(paneA, "{\n  \"x\": {\n    \"a\": 2,\n    \"b\": 1\n  }\n}")
	app.wantScreen(`A: {"b":1,"a":2}`, `B: {"d":3,"c":4}`)
}

func TestDifferencesPaneKeys(t *testing.T) {
	app := newTestAppWithDocuments(t, numberArray(100), "[]")
	app.press("enter")
	app.clipboard = "3"
	before := app.screen()
	app.press("eps]o[pzMza")
	app.terminalPaste("3")
	if got := app.screen(); got != before {
		t.Errorf("a key without a function changed the screen:\n%s", got)
	}
	if len(app.editorOpened) > 0 {
		t.Error("e opened the editor from pane 3")
	}

	app.press("jjk")
	app.wantNotOnScreen("Missing in B")
	app.press("G")
	app.wantScreen("[99]")
	app.press("g")
	app.wantScreen("Missing in B (100)")
	app.press("o")
	app.wantNotOnScreen("Document A")
}

func TestControlCharactersAreNotDrawn(t *testing.T) {
	const controls = "\x7f\u009b31m\u0085"
	valid := `{"k` + controls + `":"v` + controls + `"}`
	invalid := "\x1b[31m\x07\t\r\x00\u009b2J" + valid

	app := newTestAppWithDocuments(t, valid, `{}`)
	app.press("2")
	app.clipboard = invalid
	app.press("p")
	assertNoControls(t, app)

	app.terminalPaste("{}")
	app.press("enter")
	app.wantScreen("Missing in B")
	assertNoControls(t, app)

	app.press("1")
	app.editorSaves = func(string) (string, error) { return "", errors.New("bad\x1b]0;title\x07\n") }
	app.press("e")
	app.wantFooter("bad")
	assertNoControls(t, app)
}

func assertNoControls(t *testing.T, app *testApp) {
	t.Helper()
	for _, r := range strings.ReplaceAll(app.screen(), "\n", "") {
		if unicode.IsControl(r) {
			t.Errorf("screen contains control character %U", r)
		}
	}
}

func TestLargeDocumentsStayResponsive(t *testing.T) {
	const (
		documentBytes = 5_000_000
		limitPerKey   = 100 * time.Millisecond
	)
	record := `{"id":12345,"tags":["a","b"],"name":"some name"},`
	manyLines := "[" + strings.Repeat(record, documentBytes/len(record)) + "0]"
	oneLine := `"` + strings.Repeat("x", documentBytes) + `"`
	tests := map[string][2]string{
		"many lines":            {manyLines, manyLines},
		"long string":           {oneLine, oneLine},
		"invalid, one line":     {manyLines + "!", manyLines + "!"},
		"invalid, many newline": {strings.Repeat("\n1", documentBytes/2), "1"},
	}
	for name, documents := range tests {
		t.Run(name, func(t *testing.T) {
			app := newTestAppWithDocuments(t, documents[0], documents[1])
			const keys = "jjjkGkkg]o]o]s[s[pzazajzczoGzMzRG[o[s"
			start := time.Now()
			for _, key := range keys {
				app.press(string(key))
				app.model.View()
			}
			perKey := time.Since(start) / time.Duration(len(keys))
			t.Logf("%v per key", perKey)
			if perKey > limitPerKey {
				t.Errorf("a key press took %v on average, want at most %v", perKey, limitPerKey)
			}
		})
	}
}
