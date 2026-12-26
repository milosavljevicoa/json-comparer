package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	ellipsis = "…"
	tabStop  = "    "

	// maxBytesPerCell limits how much of a line is measured. Measuring a
	// megabytes-long line on every redraw would be too slow.
	maxBytesPerCell = 32
)

// fitWidth returns text as one line that is safe to draw and at most width
// cells wide. Text that does not fit is cut and ends with an ellipsis.
func fitWidth[T ~string | ~[]byte](text T, width int) string {
	measured := min(len(text), max(width, 1)*maxBytesPerCell)
	line := replaceControls(string(text[:measured]))
	if measured == len(text) && lipgloss.Width(line) <= width {
		return line
	}
	if width <= 1 {
		return ellipsis
	}
	return lipgloss.NewStyle().MaxWidth(width-1).Render(line) + ellipsis
}

// highlightLine replaces the styles of a line that fits in width with the cursor style.
func highlightLine(line string, width int) string {
	return lipgloss.StyleRanges(padRight(line, width), lipgloss.NewRange(0, width, cursorStyle))
}

func padRight(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-lipgloss.Width(text)))
}

// replaceControls swaps characters that a terminal could act on for visible
// stand-ins. Invalid UTF-8 becomes U+FFFD.
func replaceControls(text string) string {
	var b strings.Builder
	for _, r := range text {
		switch {
		case r == '\t':
			b.WriteString(tabStop)
		case r < ' ':
			b.WriteRune('␀' + r)
		case r == 0x7f:
			b.WriteRune('␡')
		case 0x80 <= r && r <= 0x9f:
			b.WriteRune('\uFFFD')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
