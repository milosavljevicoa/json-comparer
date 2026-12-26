package tui

import (
	"fmt"

	"charm.land/lipgloss/v2"
)

const (
	helpTitle    = "Keys"
	helpKeyWidth = 12
)

var helpHeadingStyle = lipgloss.NewStyle().Bold(true)

type keyHelp struct {
	keys, description string
}

type keyHelpGroup struct {
	heading string
	keys    []keyHelp
}

var keyHelpGroups = []keyHelpGroup{
	{"Anywhere", []keyHelp{
		{"?", "Open or close this list"},
		{"1 / 2 / 3", "Focus that pane; while zoomed, show it"},
		{"o", "Zoom the focused pane, or leave zoom"},
		{"q / Esc", "Leave zoom"},
		{"q", "Quit when not zoomed"},
		{"Ctrl+C", "Quit immediately"},
		{"/", "Search in the focused pane"},
		{"n / N", "Next or previous match"},
		{"Enter", "Compare and go to pane 3"},
		{"j / k", "Next or previous line"},
		{"Ctrl+D / U", "Half a page down or up"},
		{"g / G", "Top or bottom"},
	}},
	{"Documents (panes 1 and 2)", []keyHelp{
		{"e", "Edit in the external editor"},
		{"p", "Replace with the clipboard text"},
		{"s", "Sort the keys of every object"},
		{"]o / [o", "Next or previous object or array"},
		{"]s / [s", "Next or previous sibling"},
		{"[p", "Parent"},
		{"za", "Toggle fold"},
		{"zo / zc", "Unfold or fold"},
		{"zR / zM", "Unfold or fold all"},
	}},
}

// helpLines returns the lines of the key list.
func helpLines() []string {
	var lines []string
	for i, group := range keyHelpGroups {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, helpHeadingStyle.Render(group.heading))
		for _, key := range group.keys {
			lines = append(lines, fmt.Sprintf("  %-*s%s", helpKeyWidth, key.keys, key.description))
		}
	}
	return lines
}

func (m *model) openHelp() {
	m.mode = modeHelp
	m.helpScroll = scroller{}
}

func (m *model) handleHelpKey(key string) {
	switch key {
	case "?", "q", "esc":
		m.mode = modeNormal
	default:
		m.helpScroll.scrollBy(halfPage(key, m.helpSize().contentHeight()))
		m.helpScroll.handleKey(key)
	}
}

// helpSize is the outer size of the key list, which covers all panes.
func (m *model) helpSize() size {
	return size{m.width, m.height - footerHeight}
}

func (m *model) renderHelp() string {
	lines := helpLines()
	first, end := m.helpScroll.visibleRange(len(lines), m.helpSize().contentHeight())
	return renderFrame(helpTitle, lines[first:end], m.helpSize(), true)
}
