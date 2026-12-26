package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/milosavljevicoa/json-vizavi/compare"
)

const (
	noDifferencesText = "No differences found."
	rootPathLabel     = "(root)"
	absentValueLabel  = "(absent)"
	entryIndent       = "  "
	columnGap         = "  "
	labelA            = "A: "
	labelB            = "B: "
)

var absentStyle = lipgloss.NewStyle().Faint(true).Italic(true)

type diffGroup struct {
	kind  compare.Kind
	label string
	style lipgloss.Style
}

// diffGroups is in display order.
var diffGroups = []diffGroup{
	{compare.KindMissingInB, "Missing in B", lipgloss.NewStyle().Foreground(lipgloss.Color("9"))},
	{compare.KindMissingInA, "Missing in A", lipgloss.NewStyle().Foreground(lipgloss.Color("10"))},
	{compare.KindTypeMismatch, "Type Mismatch", lipgloss.NewStyle().Foreground(lipgloss.Color("13"))},
	{compare.KindValueMismatch, "Value Mismatch", lipgloss.NewStyle().Foreground(lipgloss.Color("11"))},
	{compare.KindArrayMismatch, "Array Mismatch", lipgloss.NewStyle().Foreground(lipgloss.Color("14"))},
}

// diffLine is one line of pane 3: a group heading or a single difference.
type diffLine struct {
	style   lipgloss.Style
	heading string              // empty for a difference
	entry   *compare.Difference // nil for a heading
}

// differences is the content of pane 3. The zero value means that no
// comparison has run.
type differences struct {
	compared bool
	outdated bool
	lines    []diffLine
	scroll   scroller
}

func newDifferences(entries []compare.Difference) differences {
	entriesByKind := map[compare.Kind][]*compare.Difference{}
	for i := range entries {
		entry := &entries[i]
		entriesByKind[entry.Kind] = append(entriesByKind[entry.Kind], entry)
	}

	var lines []diffLine
	for _, group := range diffGroups {
		members := entriesByKind[group.kind]
		if len(members) == 0 {
			continue
		}
		heading := fmt.Sprintf("%s (%d)", group.label, len(members))
		lines = append(lines, diffLine{style: group.style, heading: heading})
		for _, entry := range members {
			lines = append(lines, diffLine{style: group.style, entry: entry})
		}
	}
	return differences{compared: true, lines: lines}
}

func (d *differences) title() string {
	if d.compared && d.outdated {
		return "Differences (outdated, press Enter)"
	}
	return "Differences"
}

func (d *differences) navigate(keys string) {
	d.scroll.handleKey(keys)
}

func (d *differences) scrollBy(delta int) {
	d.scroll.scrollBy(delta)
}

func (d *differences) keepPositionVisible(height int) {
	d.scroll.clamp(len(d.lines), height)
}

func (d *differences) find(query string, direction searchDirection) (found bool) {
	lines := make([]string, len(d.lines))
	for i, line := range d.lines {
		lines[i] = line.fullText()
	}
	return d.scroll.find(lines, query, direction)
}

func (d *differences) render(width, height int, _ bool) []string {
	if !d.compared {
		return nil
	}
	if len(d.lines) == 0 {
		return []string{fitWidth(noDifferencesText, width)}
	}
	var rendered []string
	first, end := d.scroll.visibleRange(len(d.lines), height)
	for i := first; i < end; i++ {
		line := d.lines[i].render(width)
		if d.scroll.isMatch(i) {
			line = highlightLine(line, width)
		}
		rendered = append(rendered, line)
	}
	return rendered
}

func (l diffLine) render(width int) string {
	if l.entry == nil {
		return l.style.Bold(true).Render(fitWidth(l.heading, width))
	}
	const columns = 3
	columnWidth := (width - len(entryIndent) - (columns-1)*len(columnGap)) / columns
	return entryIndent + strings.Join([]string{
		padRight(l.style.Render(fitWidth(l.path(), columnWidth)), columnWidth),
		padRight(renderValue(labelA, l.entry.ValueA, columnWidth), columnWidth),
		renderValue(labelB, l.entry.ValueB, columnWidth),
	}, columnGap)
}

// fullText returns the line as shown, without cutting long paths and values.
func (l diffLine) fullText() string {
	if l.entry == nil {
		return l.heading
	}
	return strings.Join([]string{
		l.path(),
		labelA + valueText(l.entry.ValueA),
		labelB + valueText(l.entry.ValueB),
	}, columnGap)
}

func (l diffLine) path() string {
	if l.entry.Path == "" {
		return rootPathLabel
	}
	return l.entry.Path
}

func valueText(value []byte) string {
	if value == nil {
		return absentValueLabel
	}
	return string(value)
}

func renderValue(label string, value []byte, width int) string {
	width -= len(label)
	if value == nil {
		return label + absentStyle.Render(fitWidth(absentValueLabel, width))
	}
	return label + fitWidth(value, width)
}
