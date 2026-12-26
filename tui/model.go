// Package tui is the terminal interface: two document panes and a pane with
// their differences.
package tui

import (
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"

	"github.com/milosavljevicoa/json-vizavi/compare"
)

// Run shows the app and returns when the user quits.
func Run() error {
	_, err := tea.NewProgram(newModel(openExternalEditor, clipboard.ReadAll)).Run()
	return err
}

type pane int

const (
	paneA pane = iota
	paneB
	paneDifferences
)

var allPanes = []pane{paneA, paneB, paneDifferences}

func (p pane) number() int {
	return int(p) + 1
}

// paneContent is what every pane can do. Editing, pasting and sorting are not
// part of it, because only documents support them.
type paneContent interface {
	title() string
	render(width, height int, focused bool) []string
	// navigate handles a movement key or a complete key sequence, and ignores
	// any other.
	navigate(keys string)
	scrollBy(delta int)
	find(query string, direction searchDirection) (found bool)
	keepPositionVisible(height int)
}

// mode decides what key presses mean.
type mode int

const (
	modeNormal mode = iota
	modeConfirmingQuit
	modeHelp
	modeSearchInput
)

type model struct {
	openEditor    editorFunc
	readClipboard func() (string, error)

	width, height int

	documents   [2]documentPane // by paneA and paneB
	differences differences

	focus     pane
	zoomed    bool
	mode      mode
	keyPrefix string // "[", "]" or "z" while waiting for the next key
	message   string // shown in the footer until the next key press

	helpScroll  scroller
	searchInput string // being typed
	searchQuery string // last one submitted
}

func newModel(openEditor editorFunc, readClipboard func() (string, error)) *model {
	return &model{
		openEditor:    openEditor,
		readClipboard: readClipboard,
		documents:     [2]documentPane{paneA: {name: "Document A"}, paneB: {name: "Document B"}},
	}
}

// editorClosedMsg reports the result of editing the document in a pane.
type editorClosedMsg struct {
	pane  pane
	saved string
	err   error
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		cmd = m.handleKey(msg)
	case tea.PasteMsg:
		m.handleTerminalPaste(msg.Content)
	case editorClosedMsg:
		m.finishEditing(msg)
	}
	m.keepPositionsVisible()
	return m, cmd
}

func (m *model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "ctrl+c" {
		return tea.Quit
	}
	if m.isTooSmall() {
		return nil
	}
	m.message = ""
	switch m.mode {
	case modeConfirmingQuit:
		return m.answerQuitPrompt(key)
	case modeHelp:
		m.handleHelpKey(key)
		return nil
	case modeSearchInput:
		m.handleSearchInput(msg)
		return nil
	default:
		return m.handleNormalKey(key)
	}
}

func (m *model) handleNormalKey(key string) tea.Cmd {
	if m.keyPrefix != "" {
		sequence := m.keyPrefix + key
		m.keyPrefix = ""
		m.content(m.focus).navigate(sequence)
		return nil
	}

	switch key {
	case "?":
		m.openHelp()
	case "/":
		m.startSearchInput()
	case "n":
		m.search(forward)
	case "N":
		m.search(backward)
	case "[", "]", "z":
		m.keyPrefix = key
	case "1":
		m.focus = paneA
	case "2":
		m.focus = paneB
	case "3":
		m.focus = paneDifferences
	case "o":
		m.zoomed = !m.zoomed
	case "esc":
		m.zoomed = false
	case "q":
		return m.leaveZoomOrQuit()
	case "enter":
		m.compareDocuments()
	case "e":
		return m.editDocument()
	case "p":
		m.pasteFromClipboard()
	case "s":
		if document := m.focusedDocument(); document != nil {
			document.sortKeys()
		}
	default:
		m.moveInFocusedPane(key)
	}
	return nil
}

func (m *model) content(p pane) paneContent {
	if p == paneDifferences {
		return &m.differences
	}
	return &m.documents[p]
}

// focusedDocument returns nil when pane 3 is focused.
func (m *model) focusedDocument() *documentPane {
	document, _ := m.content(m.focus).(*documentPane)
	return document
}

func (m *model) moveInFocusedPane(key string) {
	content := m.content(m.focus)
	if delta := halfPage(key, m.paneSize(m.focus).contentHeight()); delta != 0 {
		content.scrollBy(delta)
		return
	}
	content.navigate(key)
}

func (m *model) leaveZoomOrQuit() tea.Cmd {
	if m.zoomed {
		m.zoomed = false
		return nil
	}
	if m.documents[paneA].isEmpty() && m.documents[paneB].isEmpty() {
		return tea.Quit
	}
	m.mode = modeConfirmingQuit
	return nil
}

func (m *model) answerQuitPrompt(key string) tea.Cmd {
	switch key {
	case "y":
		return tea.Quit
	case "n":
		m.mode = modeNormal
	}
	return nil
}

func (m *model) editDocument() tea.Cmd {
	document := m.focusedDocument()
	if document == nil {
		return nil
	}
	edited := m.focus
	return m.openEditor(document.text, func(saved string, err error) tea.Msg {
		return editorClosedMsg{pane: edited, saved: saved, err: err}
	})
}

func (m *model) finishEditing(msg editorClosedMsg) {
	if msg.err != nil {
		m.message = "Edit failed: " + msg.err.Error()
		return
	}
	// Many editors add a final newline when they save, even without an edit.
	current := m.documents[msg.pane].text
	if msg.saved == current || msg.saved == current+"\n" {
		return
	}
	m.replaceDocument(msg.pane, msg.saved)
}

func (m *model) pasteFromClipboard() {
	if m.focusedDocument() == nil {
		return
	}
	text, err := m.readClipboard()
	if err != nil {
		m.message = "Paste failed: " + err.Error()
		return
	}
	m.paste(text)
}

func (m *model) handleTerminalPaste(text string) {
	if m.isTooSmall() {
		return
	}
	text = normalizeLineBreaks(text)
	if m.mode == modeSearchInput {
		firstLine, _, _ := strings.Cut(text, "\n")
		m.searchInput += firstLine
		return
	}
	if m.mode != modeNormal || m.focusedDocument() == nil {
		return
	}
	m.keyPrefix = ""
	m.message = ""
	m.paste(text)
}

// normalizeLineBreaks undoes the conversion of newlines to carriage returns
// that many terminals apply to pasted text.
func normalizeLineBreaks(text string) string {
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
}

func (m *model) paste(text string) {
	if isBlank(text) {
		m.message = "Paste failed: the clipboard is empty"
		return
	}
	m.replaceDocument(m.focus, text)
}

func (m *model) replaceDocument(target pane, text string) {
	previous := m.documents[target].text
	m.documents[target].document = newDocument(text)
	if m.documents[target].text != previous {
		m.differences.outdated = true
	}
}

func (m *model) compareDocuments() {
	if err := m.checkComparable(); err != nil {
		m.message = "Cannot compare: " + err.Error()
		return
	}
	m.differences = newDifferences(compare.Documents(m.documents[paneA].root, m.documents[paneB].root))
	m.focus = paneDifferences
}

func (m *model) checkComparable() error {
	var problems []string
	for i := range m.documents {
		if problem := m.documents[i].problem(); problem != "" {
			problems = append(problems, fmt.Sprintf("pane %d is %s", pane(i).number(), problem))
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, ", "))
	}
	return nil
}

func (m *model) keepPositionsVisible() {
	for _, p := range allPanes {
		m.content(p).keepPositionVisible(m.paneSize(p).contentHeight())
	}
	m.helpScroll.clamp(len(helpLines()), m.helpSize().contentHeight())
}
