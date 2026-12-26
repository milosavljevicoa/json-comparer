package jsontree_test

import (
	"math"
	"strings"
	"testing"

	"github.com/milosavljevicoa/json-vizavi/jsontree"
)

// Unfolded, this document has these lines:
//
//	 0 {
//	 1   "user": {
//	 2     "name": "Ann",
//	 3     "tags": [
//	 4       1,
//	 5       2
//	 6     ],
//	 7     "none": {}
//	 8   },
//	 9   "list": [
//	10     [
//	11       true
//	12     ]
//	13   ],
//	14   "end": null
//	15 }
const viewDocument = `{"user":{"name":"Ann","tags":[1,2],"none":{}},"list":[[true]],"end":null}`

type action = func(*jsontree.View)

var (
	fold      action = (*jsontree.View).Fold
	unfold    action = (*jsontree.View).Unfold
	toggle    action = (*jsontree.View).Toggle
	foldAll   action = (*jsontree.View).FoldAll
	unfoldAll action = (*jsontree.View).UnfoldAll
	top       action = (*jsontree.View).Top
	bottom    action = (*jsontree.View).Bottom
	nextCont  action = (*jsontree.View).NextContainer
	prevCont  action = (*jsontree.View).PrevContainer
	nextSib   action = (*jsontree.View).NextSibling
	prevSib   action = (*jsontree.View).PrevSibling
	parent    action = (*jsontree.View).Parent
)

func moveBy(delta int) action {
	return func(v *jsontree.View) { v.MoveBy(delta) }
}

func newView(t *testing.T, text string, actions ...action) *jsontree.View {
	t.Helper()
	v := jsontree.NewView(mustParse(t, text))
	for _, act := range actions {
		act(v)
	}
	return v
}

func viewText(v *jsontree.View) string {
	lines := make([]string, v.Len())
	for i := range lines {
		lines[i] = v.Line(i)
	}
	return strings.Join(lines, "\n")
}

func TestNewViewMatchesFormat(t *testing.T) {
	for _, text := range []string{viewDocument, messyDocument, `1`, `{}`, `[]`, `[[],{}]`} {
		v := newView(t, text)
		if got, want := viewText(v), jsontree.Format(mustParse(t, text)); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
		if v.Cursor() != 0 {
			t.Errorf("cursor starts at %d, want 0", v.Cursor())
		}
	}
}

func TestFolding(t *testing.T) {
	unfolded := jsontree.Format(mustParse(t, viewDocument))
	const userFolded = `{
  "user": {…},
  "list": [
    [
      true
    ]
  ],
  "end": null
}`
	const onlyTagsFolded = `{
  "user": {
    "name": "Ann",
    "tags": […],
    "none": {}
  },
  "list": [
    [
      true
    ]
  ],
  "end": null
}`
	const childrenFolded = `{
  "user": {…},
  "list": […],
  "end": null
}`
	tests := []struct {
		name       string
		actions    []action
		want       string
		wantCursor int
	}{
		{"fold_object", []action{moveBy(1), fold}, userFolded, 1},
		{"fold_from_closing_line", []action{moveBy(8), fold}, userFolded, 1},
		{"toggle_from_closing_line", []action{moveBy(8), toggle}, userFolded, 1},
		{"fold_twice", []action{moveBy(1), fold, fold}, userFolded, 1},
		{"unfold", []action{moveBy(1), fold, unfold}, unfolded, 1},
		{"toggle_twice", []action{moveBy(1), toggle, toggle}, unfolded, 1},
		{"unfold_from_closing_line", []action{moveBy(8), unfold}, unfolded, 8},
		{"fold_from_scalar", []action{moveBy(2), fold}, userFolded, 1},
		{"toggle_from_scalar", []action{moveBy(2), toggle}, userFolded, 1},
		{"scalar_unfold", []action{moveBy(2), unfold}, unfolded, 2},
		{"fold_from_empty_container", []action{moveBy(7), fold}, userFolded, 1},
		{"fold_from_top_level_scalar", []action{bottom, moveBy(-1), fold}, `{…}`, 0},
		{"toggle_from_empty_container", []action{moveBy(7), toggle}, userFolded, 1},
		{"unfold_restores_inner_folds", []action{moveBy(3), fold, parent, fold, unfold}, onlyTagsFolded, 1},
		{"fold_all", []action{moveBy(11), foldAll}, `{…}`, 0},
		{"fold_all_then_unfold_root", []action{foldAll, unfold}, childrenFolded, 0},
		{"unfold_all", []action{foldAll, unfoldAll}, unfolded, 0},
		{"unfold_all_keeps_cursor_line", []action{moveBy(1), fold, bottom, unfoldAll}, unfolded, 15},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := newView(t, viewDocument, tt.actions...)
			if got := viewText(v); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
			if v.Cursor() != tt.wantCursor {
				t.Errorf("got cursor %d, want %d", v.Cursor(), tt.wantCursor)
			}
		})
	}
}

func TestFoldAllLeavesScalarsAndEmptyContainers(t *testing.T) {
	for _, text := range []string{`1`, `{}`, `[]`} {
		if got := viewText(newView(t, text, foldAll)); got != text {
			t.Errorf("got %s, want %s", got, text)
		}
	}
}

func TestNavigation(t *testing.T) {
	tests := []struct {
		name    string
		actions []action
		want    int
	}{
		{"down", []action{moveBy(3)}, 3},
		{"up", []action{moveBy(3), moveBy(-1)}, 2},
		{"up_stops_at_first", []action{moveBy(2), moveBy(-5)}, 0},
		{"down_stops_at_last", []action{moveBy(100)}, 15},
		{"extreme_down", []action{moveBy(1), moveBy(math.MaxInt)}, 15},
		{"extreme_up", []action{moveBy(1), moveBy(math.MinInt)}, 0},
		{"bottom", []action{bottom}, 15},
		{"top", []action{bottom, top}, 0},
		{"down_skips_folded", []action{moveBy(1), fold, moveBy(1)}, 2},

		{"next_container_goes_deeper", []action{moveBy(1), nextCont}, 3},
		{"next_container_visits_empty", []action{moveBy(3), nextCont}, 7},
		{"next_container_goes_shallower", []action{moveBy(7), nextCont}, 9},
		{"next_container_skips_folded_contents", []action{moveBy(1), fold, nextCont}, 2},
		{"next_container_visits_folded", []action{moveBy(9), fold, top, nextCont, nextCont, nextCont, nextCont}, 9},
		{"next_container_none", []action{moveBy(12), nextCont}, 12},
		{"prev_container", []action{moveBy(9), prevCont}, 7},
		{"prev_container_from_closing_line", []action{moveBy(6), prevCont}, 3},
		{"prev_container_skips_folded_contents", []action{moveBy(1), fold, moveBy(1), prevCont}, 1},
		{"prev_container_none", []action{prevCont}, 0},

		{"next_sibling_over_container", []action{moveBy(1), nextSib}, 9},
		{"next_sibling_from_closing_line", []action{moveBy(8), nextSib}, 9},
		{"next_sibling_over_folded", []action{moveBy(1), fold, nextSib}, 2},
		{"next_sibling_in_array", []action{moveBy(4), nextSib}, 5},
		{"next_sibling_none", []action{moveBy(5), nextSib}, 5},
		{"next_sibling_none_from_closing_line", []action{moveBy(12), nextSib}, 12},
		{"next_sibling_root", []action{nextSib}, 0},
		{"next_sibling_root_closing_line", []action{bottom, nextSib}, 15},
		{"prev_sibling_to_first_line", []action{moveBy(9), prevSib}, 1},
		{"prev_sibling_from_closing_line", []action{moveBy(13), prevSib}, 1},
		{"prev_sibling_over_folded", []action{moveBy(1), fold, moveBy(1), prevSib}, 1},
		{"prev_sibling_none", []action{moveBy(2), prevSib}, 2},
		{"prev_sibling_root", []action{prevSib}, 0},
		{"prev_sibling_root_closing_line", []action{bottom, prevSib}, 15},

		{"parent_of_scalar", []action{moveBy(5), parent}, 3},
		{"parent_of_container", []action{moveBy(3), parent}, 1},
		{"parent_from_closing_line", []action{moveBy(6), parent}, 1},
		{"parent_after_fold_above", []action{moveBy(1), fold, moveBy(3), parent}, 3},
		{"parent_of_root", []action{parent}, 0},
		{"parent_of_root_closing_line", []action{bottom, parent}, 15},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newView(t, viewDocument, tt.actions...).Cursor(); got != tt.want {
				t.Errorf("got cursor %d, want %d", got, tt.want)
			}
		})
	}
}

// BenchmarkFoldLargeDocument uses about 5 MB with as many lines as possible,
// which is the slowest case for folding.
func BenchmarkFoldLargeDocument(b *testing.B) {
	root, err := jsontree.Parse("[[1]" + strings.Repeat(",1", 2_500_000) + "]")
	if err != nil {
		b.Fatal(err)
	}
	v := jsontree.NewView(root)
	v.MoveBy(1)
	for b.Loop() {
		v.Toggle()
	}
}

func BenchmarkOpenLargeDocument(b *testing.B) {
	record := `{"id":12345,"name":"Some name","tags":["a","b"],"nested":{"x":1.5,"y":null}}`
	text := "[" + record + strings.Repeat(","+record, 5_000_000/len(record)) + "]"
	for b.Loop() {
		root, err := jsontree.Parse(text)
		if err != nil {
			b.Fatal(err)
		}
		jsontree.NewView(root)
		jsontree.Format(root)
	}
}

func TestMoveToLine(t *testing.T) {
	unfolded := strings.Split(jsontree.Format(mustParse(t, viewDocument)), "\n")
	for line, want := range unfolded {
		v := newView(t, viewDocument, foldAll)
		v.MoveToLine(line)
		if got := v.CursorLine(); got != line {
			t.Errorf("CursorLine() = %d, want %d", got, line)
		}
		got := strings.TrimSuffix(strings.Replace(v.Line(v.Cursor()), "…", "", 1), ",")
		if !strings.HasPrefix(got, strings.TrimSuffix(want, ",")) {
			t.Errorf("line %d shows %q, want %q", line, got, want)
		}
	}
}
