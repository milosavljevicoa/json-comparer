package jsontree

import (
	"slices"
	"strings"
)

// View is a foldable list of a document's formatted lines, with a cursor.
type View struct {
	lines   layout
	folded  []bool // by index in lines; set only on first lines of containers
	visible []int  // indexes in lines, ascending
	cursor  int    // index in visible
}

// NewView returns a fully unfolded view with the cursor on the first line.
func NewView(root *Node) *View {
	lines := newLayout(root)
	v := &View{lines: lines, folded: make([]bool, len(lines))}
	v.refresh(0)
	return v
}

// Len returns the number of visible lines.
func (v *View) Len() int {
	return len(v.visible)
}

// Line returns the indented text of visible line i.
func (v *View) Line(i int) string {
	var b strings.Builder
	current := v.visible[i]
	if v.folded[current] {
		v.lines.writeFoldedLine(&b, current)
	} else {
		v.lines.writeLine(&b, current)
	}
	return b.String()
}

// Cursor returns the index of the cursor's visible line.
func (v *View) Cursor() int {
	return v.cursor
}

// MoveBy moves the cursor by delta lines, stopping at the first and last.
func (v *View) MoveBy(delta int) {
	toTop, toBottom := -v.cursor, v.Len()-1-v.cursor
	v.cursor += min(max(delta, toTop), toBottom)
}

// Top moves to the first visible line.
func (v *View) Top() {
	v.cursor = 0
}

// Bottom moves to the last visible line.
func (v *View) Bottom() {
	v.cursor = v.Len() - 1
}

// NextContainer moves to the nearest visible container after the cursor.
func (v *View) NextContainer() {
	for i := v.cursor + 1; i < v.Len(); i++ {
		if v.startsContainer(i) {
			v.cursor = i
			return
		}
	}
}

// PrevContainer moves to the nearest visible container before the cursor.
func (v *View) PrevContainer() {
	for i := v.cursor - 1; i >= 0; i-- {
		if v.startsContainer(i) {
			v.cursor = i
			return
		}
	}
}

// NextSibling moves to the sibling after the node at the cursor.
func (v *View) NextSibling() {
	if sibling, ok := v.lines.nextSibling(v.CursorLine()); ok {
		v.moveTo(sibling)
	}
}

// PrevSibling moves to the sibling before the node at the cursor.
func (v *View) PrevSibling() {
	if sibling, ok := v.lines.prevSibling(v.CursorLine()); ok {
		v.moveTo(sibling)
	}
}

// Parent moves to the container that holds the node at the cursor.
func (v *View) Parent() {
	if parent := v.lines[v.CursorLine()].parent; parent != noParent {
		v.moveTo(parent)
	}
}

// Toggle unfolds the container at the cursor if it is folded. Otherwise it
// folds like Fold.
func (v *View) Toggle() {
	if v.folded[v.CursorLine()] {
		v.Unfold()
	} else {
		v.Fold()
	}
}

// Fold folds the container at the cursor and moves the cursor to its line. On a
// scalar or an empty container, it folds the container that holds it.
func (v *View) Fold() {
	current := v.CursorLine()
	start := v.lines[current].start
	if !v.lines.isFoldable(current) {
		start = v.lines[current].parent
	}
	if start == noParent {
		return
	}
	v.folded[start] = true
	v.refresh(start)
}

// Unfold unfolds the container at the cursor. Containers inside it keep their
// own fold state.
func (v *View) Unfold() {
	current := v.CursorLine()
	if !v.folded[current] {
		return
	}
	v.folded[current] = false
	v.refresh(current)
}

// FoldAll folds every non-empty container, including the root.
func (v *View) FoldAll() {
	for i := range v.lines {
		v.folded[i] = v.lines.isFoldable(i) && !v.lines.isClosing(i)
	}
	v.refresh(0)
}

// UnfoldAll unfolds every container.
func (v *View) UnfoldAll() {
	current := v.CursorLine()
	clear(v.folded)
	v.refresh(current)
}

// CursorLine returns the index of the cursor's line in the unfolded document.
func (v *View) CursorLine() int {
	return v.visible[v.cursor]
}

// MoveToLine moves to a line given by its index in the unfolded document, and
// unfolds the containers that hide it.
func (v *View) MoveToLine(target int) {
	if v.lines.isClosing(target) {
		v.folded[v.lines[target].start] = false
	}
	for parent := v.lines[target].parent; parent != noParent; parent = v.lines[parent].parent {
		v.folded[parent] = false
	}
	v.refresh(target)
}

func (v *View) startsContainer(i int) bool {
	current := v.visible[i]
	return v.lines[current].node.isContainer() && !v.lines.isClosing(current)
}

// refresh recomputes the visible lines and puts the cursor on cursorLine,
// which must be visible.
func (v *View) refresh(cursorLine int) {
	v.visible = v.visible[:0]
	for i := 0; i < len(v.lines); i++ {
		v.visible = append(v.visible, i)
		if v.folded[i] {
			i = v.lines[i].end
		}
	}
	v.moveTo(cursorLine)
}

// moveTo puts the cursor on a line given by its index in lines.
func (v *View) moveTo(target int) {
	position, found := slices.BinarySearch(v.visible, target)
	if !found {
		panic("jsontree: cursor target is hidden")
	}
	v.cursor = position
}
