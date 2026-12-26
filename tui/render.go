package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	minWidth  = 60
	minHeight = 15

	footerHeight       = 1
	documentsHeightPct = 60
	borderSize         = 2 // both sides together

	tooSmallText = "terminal too small"
	quitPrompt   = "Quit? y/n"

	documentKeys    = "e edit  p paste  s sort  Enter compare"
	differencesKeys = "Enter compare  j/k g/G scroll"
	navigationKeys  = "j/k/g/G ]o/[o ]s/[s [p move  za/o/c/R/M fold"
	normalKeys      = "1-3 focus  o zoom  q quit"
	zoomedKeys      = "1-3 switch  o/q/Esc unzoom"
	generalKeys     = "? keys  / search"
	helpFooterKeys  = "j/k g/G scroll  ?/q/Esc close"
)

var (
	focusedColor   = lipgloss.Color("12")
	unfocusedColor = lipgloss.Color("8")
	keysStyle      = lipgloss.NewStyle().Faint(true)
	messageStyle   = lipgloss.NewStyle().Bold(true)
)

// size is the outer size of a pane, including its border.
type size struct {
	width, height int
}

func (s size) contentWidth() int {
	return s.width - borderSize
}

func (s size) contentHeight() int {
	return s.height - borderSize
}

func (m *model) isTooSmall() bool {
	return m.width < minWidth || m.height < minHeight
}

func (m *model) paneSize(p pane) size {
	panesHeight := m.height - footerHeight
	if m.zoomed && p == m.focus {
		return size{m.width, panesHeight}
	}
	documentsHeight := panesHeight * documentsHeightPct / 100
	leftWidth := m.width / 2
	switch p {
	case paneA:
		return size{leftWidth, documentsHeight}
	case paneB:
		return size{m.width - leftWidth, documentsHeight}
	default:
		return size{m.width, panesHeight - documentsHeight}
	}
}

func (m *model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	return view
}

func (m *model) render() string {
	if m.isTooSmall() {
		return tooSmallText
	}
	if m.mode == modeHelp {
		return m.renderHelp() + "\n" + m.renderFooter()
	}
	return m.renderPanes() + "\n" + m.renderFooter()
}

func (m *model) renderPanes() string {
	if m.zoomed {
		return m.renderPane(m.focus)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top, m.renderPane(paneA), m.renderPane(paneB)),
		m.renderPane(paneDifferences),
	)
}

func (m *model) renderPane(p pane) string {
	outer := m.paneSize(p)
	focused := p == m.focus
	title := fmt.Sprintf("%d %s", p.number(), m.paneTitle(p))
	return renderFrame(title, m.paneContent(p, outer, focused), outer, focused)
}

func (m *model) paneTitle(p pane) string {
	switch p {
	case paneA:
		return "Document A"
	case paneB:
		return "Document B"
	default:
		return m.differences.title()
	}
}

func (m *model) paneContent(p pane, outer size, focused bool) []string {
	if p == paneDifferences {
		return m.differences.render(outer.contentWidth(), outer.contentHeight())
	}
	return m.documents[p].render(outer.contentWidth(), outer.contentHeight(), focused)
}

// renderFrame draws a border with the title in its top edge. The content must
// already fit inside the frame.
func renderFrame(title string, content []string, outer size, focused bool) string {
	border, color := lipgloss.RoundedBorder(), unfocusedColor
	if focused {
		border, color = lipgloss.ThickBorder(), focusedColor
	}

	titleText := border.Top + " " + title + " "
	fill := strings.Repeat(border.Top, outer.contentWidth()-lipgloss.Width(titleText))
	topEdge := lipgloss.NewStyle().Foreground(color).Bold(focused).
		Render(border.TopLeft + titleText + fill + border.TopRight)

	body := lipgloss.NewStyle().
		Border(border, false, true, true, true).
		BorderForeground(color).
		Width(outer.width).
		Height(outer.height - 1).
		Render(strings.Join(content, "\n"))
	return topEdge + "\n" + body
}

func (m *model) renderFooter() string {
	switch {
	case m.mode == modeConfirmingQuit:
		return messageStyle.Render(quitPrompt)
	case m.mode == modeHelp:
		return keysStyle.Render(helpFooterKeys)
	case m.mode == modeSearchInput:
		return messageStyle.Render(fitWidth("/"+m.searchInput, m.width-1)) + cursorStyle.Render(" ")
	case m.message != "":
		return messageStyle.Render(fitWidth(m.message, m.width))
	default:
		return keysStyle.Render(fitWidth(m.availableKeys(), m.width))
	}
}

func (m *model) availableKeys() string {
	layoutKeys := normalKeys
	if m.zoomed {
		layoutKeys = zoomedKeys
	}
	if m.focus == paneDifferences {
		return strings.Join([]string{generalKeys, differencesKeys, layoutKeys}, "  ")
	}
	return strings.Join([]string{generalKeys, documentKeys, layoutKeys, navigationKeys}, "  ")
}
