---
status: done
completed: 2026-12-26
---

# parse-and-fold-json

**Goal**: Create the `jsontree` package, which parses JSON without losing key order and provides formatting, key sorting, folding and structural navigation. The comparison engine and the TUI both build on it.

## Domain
- **Node**: any JSON value: an object, an array or a scalar.
- **Container**: an object or an array, including an empty one.
- **Sibling**: a node with the same parent container.
- **Fold**: hiding a container's contents so that it takes one line. It never changes the document.
- **Sort keys**: reordering object keys alphabetically. Values and array element order do not change.

## Current state
- No order-preserving parser exists. The engine parses into Go maps with `json.Unmarshal`, which loses key order: `compare/compare.go:30`, `compare/compare.go:33`.
- The only existing formatting is in browser code, the `prettyPrint` function in `static/app.js`. There is no Go equivalent.
- The module is named `json-comparer` and has no dependencies: `go.mod:1`.

## Requirements

**Parsing**
1. `Parse` accepts exactly one JSON value of any type, with optional surrounding whitespace. Anything else, including empty text or trailing content, returns a `*ParseError`.
2. Object keys keep their source order.
3. Numbers and strings keep their exact source spelling: `1.0`, `1e3`, `9007199254740993` and `"\u0041"` are not rewritten.
4. A key repeated within one object is an error at the position of the second occurrence. Keys are compared after decoding escapes, so `"a"` and `"\u0061"` are duplicates.
5. Error positions are 1-based. `Column` counts characters, not bytes.
6. Nesting deeper than 10,000 levels is an error, not a crash. `encoding/json` has the same limit.

**Output**

7. `Format` uses a 2-space indent and one line per scalar, opening bracket and closing bracket. Empty containers print as `{}` or `[]`.
8. `Compact` prints the value on one line with no whitespace outside strings.
9. Parsing the output of `Format` or `Compact` gives an equal tree.
10. `SortKeys` sorts the keys of every object at every depth, including objects inside arrays. It compares decoded keys with Go string ordering. It does not change values or array element order.

**View**

11. A new view is fully unfolded with the cursor on the first line. When unfolded, its lines match the output of `Format`.
12. A folded container takes one line that shows its key, if any, its bracket type and an ellipsis, for example `"user": {…}`. Trailing commas are kept.
13. Folding, unfolding and toggling act on the container at the cursor. A closing-bracket line belongs to its container; folding from it moves the cursor to the container's line. On a scalar or an empty container, folding and toggling fold the container that holds it and move the cursor to that container's line; unfolding does nothing. A root scalar or empty root container cannot be folded.
14. Unfolding a container restores the fold state of the containers inside it. `UnfoldAll` unfolds everything.
15. `FoldAll` folds every non-empty container, including the root. If the cursor's line becomes hidden, the cursor moves to the nearest visible ancestor.
16. Next and previous container move to the opening line of the nearest visible container after or before the cursor, at any depth. Contents of folded containers are skipped.
17. Next and previous sibling, and parent, move to the first line of that node.
18. A move with no target leaves the cursor where it is. Line movement stops at the first and last visible lines.

## Contracts
Provided to later specs, in package `json-comparer/jsontree`:

```go
type Kind int

const (
	Object Kind = iota
	Array
	String
	Number
	Bool
	Null
)

type Node struct {
	Kind     Kind
	Key      string  // decoded key; meaningful only when the parent is an object
	Literal  string  // exact source text of a scalar; empty for containers
	Children []*Node // in document order; nil for scalars
}

type ParseError struct {
	Line, Column int
	Msg          string
}

func (e *ParseError) Error() string // includes the line and column

func Parse(text string) (*Node, error) // the error is always a *ParseError
func Format(n *Node) string
func Compact(n *Node) string
func SortKeys(n *Node) // in place

type View struct{ /* unexported */ }

func NewView(root *Node) *View
func (v *View) Len() int          // number of visible lines
func (v *View) Line(i int) string // indented text of visible line i
func (v *View) Cursor() int       // index of the cursor's visible line
func (v *View) MoveBy(delta int)
func (v *View) Top()
func (v *View) Bottom()
func (v *View) NextContainer()
func (v *View) PrevContainer()
func (v *View) NextSibling()
func (v *View) PrevSibling()
func (v *View) Parent()
func (v *View) Toggle()
func (v *View) Fold()
func (v *View) Unfold()
func (v *View) FoldAll()
func (v *View) UnfoldAll()
```

Extra exported fields or unexported helpers are allowed if needed, for example to preserve the source spelling of keys. The names above must not change.

## Constraints / Non-goals
- Standard library only. The TUI dependencies belong to spec 03.
- No terminal code, colours or key handling in this package, so that it can be tested without a terminal.
- No search, undo or syntax highlighting.
- Do not change `compare`, `main.go` or `static/`.

## Architecture decisions
- The tree is separate from the comparison engine's current map-based parse because Go maps drop key order, and both the display and the difference order need it.
- Arrays fold and navigate exactly like objects.
- Duplicate keys are rejected because the current parser silently keeps only the last value, which could hide a real difference.
- `Line(i)` returns one line at a time so that the TUI can draw only what is on screen. This keeps 5 MB documents responsive.

## References
- **Example to copy**: `compare/compare.go` for package style.
- **Conventions**: table-driven tests in the same package, as in `compare/compare_test.go:9`. One directory per package at the repo root.

## Verification
- **Setup**: none.
- **Run**: `go build ./... && go vet ./... && go test ./...`
- **Done when**: all commands pass, and tests in `jsontree/` cover every numbered requirement, including error positions, duplicate keys, the nesting limit, and navigation around folded containers.
- **Manual check**: none.
