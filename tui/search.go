package tui

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

type searchDirection int

const (
	forward  searchDirection = 1
	backward searchDirection = -1
)

// findLine returns the nearest line that contains the query, ignoring case.
// It starts beside the origin, wraps around, and checks the origin last.
func findLine(lines []string, query string, origin int, direction searchDirection) (index int, found bool) {
	query = strings.ToLower(query)
	count := len(lines)
	for distance := 1; distance <= count; distance++ {
		i := (origin + int(direction)*distance + 2*count) % count
		if strings.Contains(strings.ToLower(lines[i]), query) {
			return i, true
		}
	}
	return 0, false
}

func (m *model) startSearchInput() {
	m.mode = modeSearchInput
	m.searchInput = ""
}

func (m *model) handleSearchInput(key tea.KeyPressMsg) {
	switch key.String() {
	case "enter":
		m.submitSearch()
	case "esc":
		m.mode = modeNormal
	case "backspace":
		_, lastSize := utf8.DecodeLastRuneInString(m.searchInput)
		m.searchInput = m.searchInput[:len(m.searchInput)-lastSize]
	default:
		m.searchInput += key.Text
	}
}

func (m *model) submitSearch() {
	m.mode = modeNormal
	if m.searchInput == "" {
		return
	}
	m.searchQuery = m.searchInput
	m.search(forward)
}

// search moves the focused pane to the nearest match of the last query.
func (m *model) search(direction searchDirection) {
	if m.searchQuery == "" {
		m.message = "Nothing to repeat: press / to search"
		return
	}
	if !m.findInFocusedPane(direction) {
		m.message = "Not found: " + m.searchQuery
	}
}

func (m *model) findInFocusedPane(direction searchDirection) (found bool) {
	if document := m.focusedDocument(); document != nil {
		return document.find(m.searchQuery, direction)
	}
	return m.differences.find(m.searchQuery, direction)
}
