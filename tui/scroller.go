package tui

import "math"

// scroller tracks which line of a pane is drawn first. Key presses may move it
// out of range; clamp brings it back once the pane height is known.
type scroller struct {
	top   int
	match *int // line found by the last search, or nil
}

func (s *scroller) handleKey(key string) {
	switch key {
	case "j":
		s.top++
	case "k":
		s.top--
	case "g":
		s.top = 0
	case "G":
		s.top = math.MaxInt
	}
}

// halfPage returns how many lines a half-page key scrolls: negative for up, and
// 0 for any other key.
func halfPage(key string, height int) int {
	switch key {
	case "ctrl+d":
		return height / 2
	case "ctrl+u":
		return -height / 2
	default:
		return 0
	}
}

func (s *scroller) scrollBy(delta int) {
	s.top += delta
}

func (s *scroller) clamp(lineCount, height int) {
	s.top = max(0, min(s.top, lineCount-height))
}

// reveal scrolls as little as possible to make a line visible.
func (s *scroller) reveal(line, height int) {
	s.top = min(max(s.top, line-height+1), line)
}

// find scrolls to the nearest line that contains the query.
func (s *scroller) find(lines []string, query string, direction searchDirection) (found bool) {
	line, found := findLine(lines, query, s.searchOrigin(direction), direction)
	if found {
		s.match = &line
		s.top = line
	}
	return found
}

// searchOrigin makes a first forward search include the top line.
func (s *scroller) searchOrigin(direction searchDirection) int {
	switch {
	case s.match != nil:
		return *s.match
	case direction == forward:
		return s.top - 1
	default:
		return s.top
	}
}

func (s *scroller) isMatch(line int) bool {
	return s.match != nil && *s.match == line
}

// visibleRange returns the half-open range of lines to draw.
func (s *scroller) visibleRange(lineCount, height int) (first, end int) {
	return s.top, min(lineCount, s.top+height)
}
