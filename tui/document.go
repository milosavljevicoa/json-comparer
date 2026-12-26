package tui

import (
	"errors"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/milosavljevicoa/json-vizavi/jsontree"
)

const emptyDocumentHint = "Empty. Press e to edit or p to paste."

var (
	hintStyle   = lipgloss.NewStyle().Faint(true)
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	cursorStyle = lipgloss.NewStyle().Reverse(true)
)

// document is the JSON in pane 1 or 2. The zero value is an empty document.
type document struct {
	text   string // formatted when valid, exactly as entered when invalid
	scroll scroller

	// Set only when the document is valid.
	root *jsontree.Node
	view *jsontree.View

	// Set only when the document is invalid.
	parseErr *jsontree.ParseError
	rawLines []string
}

// documentPane is pane 1 or 2. Its name stays when the document is replaced.
type documentPane struct {
	document
	name string
}

func (p *documentPane) title() string {
	return p.name
}

// newDocument reads text entered by the user. Blank text gives an empty document.
func newDocument(text string) document {
	if isBlank(text) {
		return document{}
	}
	root, err := jsontree.Parse(text)
	if err != nil {
		return newInvalidDocument(text, err)
	}
	return newValidDocument(root)
}

func newValidDocument(root *jsontree.Node) document {
	return document{text: jsontree.Format(root), root: root, view: jsontree.NewView(root)}
}

func newInvalidDocument(text string, err error) document {
	var parseErr *jsontree.ParseError
	if !errors.As(err, &parseErr) {
		panic("tui: jsontree.Parse returned an unexpected error type: " + err.Error())
	}
	return document{text: text, parseErr: parseErr, rawLines: strings.Split(text, "\n")}
}

func isBlank(text string) bool {
	return strings.TrimSpace(text) == ""
}

func (d *document) isEmpty() bool {
	return d.text == ""
}

func (d *document) isValid() bool {
	return d.root != nil
}

// problem says why the document cannot be compared, or "" when it can.
func (d *document) problem() string {
	switch {
	case d.isEmpty():
		return "empty"
	case !d.isValid():
		return "invalid"
	default:
		return ""
	}
}

func (d *document) sortKeys() {
	if !d.isValid() {
		return
	}
	jsontree.SortKeys(d.root)
	*d = newValidDocument(d.root)
}

var viewActions = map[string]func(*jsontree.View){
	"j":  func(v *jsontree.View) { v.MoveBy(1) },
	"k":  func(v *jsontree.View) { v.MoveBy(-1) },
	"g":  (*jsontree.View).Top,
	"G":  (*jsontree.View).Bottom,
	"]o": (*jsontree.View).NextContainer,
	"[o": (*jsontree.View).PrevContainer,
	"]s": (*jsontree.View).NextSibling,
	"[s": (*jsontree.View).PrevSibling,
	"[p": (*jsontree.View).Parent,
	"za": (*jsontree.View).Toggle,
	"zo": (*jsontree.View).Unfold,
	"zc": (*jsontree.View).Fold,
	"zR": (*jsontree.View).UnfoldAll,
	"zM": (*jsontree.View).FoldAll,
}

// navigate handles a movement or folding key, or a complete key sequence.
func (d *document) navigate(keys string) {
	if !d.isValid() {
		d.scroll.handleKey(keys)
		return
	}
	if action, exists := viewActions[keys]; exists {
		action(d.view)
	}
}

// scrollBy moves the cursor along, so that it keeps its place on the screen.
func (d *document) scrollBy(delta int) {
	d.scroll.scrollBy(delta)
	if d.isValid() {
		d.view.MoveBy(delta)
	}
}

// find moves to the nearest line that contains the query, unfolding what hides it.
func (d *document) find(query string, direction searchDirection) (found bool) {
	if !d.isValid() {
		return d.scroll.find(d.rawLines, query, direction)
	}
	line, found := findLine(strings.Split(d.text, "\n"), query, d.view.CursorLine(), direction)
	if found {
		d.view.MoveToLine(line)
	}
	return found
}

// keepPositionVisible adjusts the scrolling after a change of the document,
// its cursor or the pane height.
func (d *document) keepPositionVisible(height int) {
	if !d.isValid() {
		d.scroll.clamp(len(d.rawLines), rawTextHeight(height))
		return
	}
	d.scroll.reveal(d.view.Cursor(), height)
	d.scroll.clamp(d.view.Len(), height)
}

// rawTextHeight leaves room for the error message above an invalid text.
func rawTextHeight(height int) int {
	return height - 1
}

func (d *document) render(width, height int, focused bool) []string {
	switch {
	case d.isEmpty():
		return []string{hintStyle.Render(fitWidth(emptyDocumentHint, width))}
	case !d.isValid():
		return d.renderInvalid(width, height)
	default:
		return d.renderValid(width, height, focused)
	}
}

func (d *document) renderInvalid(width, height int) []string {
	lines := []string{errorStyle.Render(fitWidth("Invalid JSON: "+d.parseErr.Error(), width))}
	first, end := d.scroll.visibleRange(len(d.rawLines), rawTextHeight(height))
	for i := first; i < end; i++ {
		line := fitWidth(strings.TrimSuffix(d.rawLines[i], "\r"), width)
		if d.scroll.isMatch(i) {
			line = highlightLine(line, width)
		} else {
			line = colorizeJSON(line)
		}
		lines = append(lines, line)
	}
	return lines
}

func (d *document) renderValid(width, height int, focused bool) []string {
	var lines []string
	first, end := d.scroll.visibleRange(d.view.Len(), height)
	for i := first; i < end; i++ {
		line := fitWidth(d.view.Line(i), width)
		if focused && i == d.view.Cursor() {
			line = highlightLine(line, width)
		} else {
			line = colorizeJSON(line)
		}
		lines = append(lines, line)
	}
	return lines
}
