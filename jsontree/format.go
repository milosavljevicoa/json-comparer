package jsontree

import "strings"

const (
	indentUnit = "  "
	ellipsis   = "…"
)

// Format returns the value with a 2-space indent and no trailing newline.
func Format(n *Node) string {
	lines := newLayout(n)
	var b strings.Builder
	for i := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		lines.writeLine(&b, i)
	}
	return b.String()
}

// Compact returns the value on one line with no whitespace outside strings.
func Compact(n *Node) string {
	var b strings.Builder
	writeCompact(&b, n)
	return b.String()
}

func writeCompact(b *strings.Builder, n *Node) {
	if !n.isContainer() {
		b.WriteString(n.Literal)
		return
	}
	opening, closing := n.brackets()
	b.WriteString(opening)
	for i, child := range n.Children {
		if i > 0 {
			b.WriteByte(',')
		}
		if n.Kind == Object {
			b.WriteString(child.KeyLiteral)
			b.WriteByte(':')
		}
		writeCompact(b, child)
	}
	b.WriteString(closing)
}

// layout holds every line of a formatted, fully unfolded document.
type layout []line

const noParent = -1

// line is one formatted line. A non-empty container has two lines, for its
// opening and closing brackets; any other node has one.
type line struct {
	node       *Node
	parent     int // index of the parent's first line, or noParent
	depth      int
	start, end int // indexes of the node's first and last lines
}

func newLayout(root *Node) layout {
	var l layout
	l.add(root, noParent, 0)
	return l
}

func (l *layout) add(n *Node, parent, depth int) {
	start := len(*l)
	*l = append(*l, line{node: n, parent: parent, depth: depth, start: start, end: start})
	if len(n.Children) == 0 {
		return
	}
	for _, child := range n.Children {
		l.add(child, start, depth+1)
	}
	end := len(*l)
	(*l)[start].end = end
	*l = append(*l, line{node: n, parent: parent, depth: depth, start: start, end: end})
}

func (l layout) isFoldable(i int) bool {
	return l[i].start < l[i].end
}

func (l layout) isClosing(i int) bool {
	return l.isFoldable(i) && i == l[i].end
}

// nextSibling returns the first line of the sibling after the node on line i.
func (l layout) nextSibling(i int) (sibling int, ok bool) {
	next := l[i].end + 1
	if next >= len(l) || l.isClosing(next) {
		return 0, false
	}
	return next, true
}

// prevSibling returns the first line of the sibling before the node on line i.
func (l layout) prevSibling(i int) (sibling int, ok bool) {
	previous := l[i].start - 1
	if previous == l[i].parent {
		return 0, false
	}
	return l[previous].start, true
}

func (l layout) writeLine(b *strings.Builder, i int) {
	n := l[i].node
	if !n.isContainer() {
		l.writeIndentAndKey(b, i)
		b.WriteString(n.Literal)
		l.writeComma(b, i)
		return
	}

	opening, closing := n.brackets()
	switch {
	case l.isClosing(i):
		l.writeIndent(b, i)
		b.WriteString(closing)
		l.writeComma(b, i)
	case l.isFoldable(i):
		l.writeIndentAndKey(b, i)
		b.WriteString(opening)
	default:
		l.writeIndentAndKey(b, i)
		b.WriteString(opening + closing)
		l.writeComma(b, i)
	}
}

func (l layout) writeFoldedLine(b *strings.Builder, i int) {
	opening, closing := l[i].node.brackets()
	l.writeIndentAndKey(b, i)
	b.WriteString(opening + ellipsis + closing)
	l.writeComma(b, i)
}

func (l layout) writeIndent(b *strings.Builder, i int) {
	for range l[i].depth {
		b.WriteString(indentUnit)
	}
}

func (l layout) writeIndentAndKey(b *strings.Builder, i int) {
	l.writeIndent(b, i)
	parent := l[i].parent
	if parent != noParent && l[parent].node.Kind == Object {
		b.WriteString(l[i].node.KeyLiteral)
		b.WriteString(": ")
	}
}

func (l layout) writeComma(b *strings.Builder, i int) {
	if _, ok := l.nextSibling(i); ok {
		b.WriteByte(',')
	}
}
