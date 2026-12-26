---
status: done
completed: 2026-12-26
depends-on: 01-rename-to-json-vizavi.md
---

# compare-parsed-trees-and-unify-panes

**Goal**: remove leftovers of the old web app from the `compare` API, stop parsing each document twice, and replace most "is this pane 3?" checks in the TUI with one small shared interface. The app behaves exactly as before.

## Domain
- **Document**: the JSON in pane 1 (A) or pane 2 (B). It can be empty, valid or invalid.
- **Comparison**: one run that finds the differences between two valid documents. It runs only when the user presses `Enter`.
- **Difference**: one path at which the two documents do not agree, with its kind and both values.
- **Absent**: a value that one document does not have. It is not the same as JSON `null`.

## Current state
- `CompareJSON(a, b string) ([]DiffEntry, error)` parses both texts, then compares the trees — `compare/compare.go:32-44`
- `DiffEntry` has JSON tags and `json.RawMessage` values, from when it was sent to a browser — `compare/compare.go:13-18`
- The five kinds are untyped string constants, and `mismatchKinds` and `report` use plain strings — `compare/compare.go:21-27`, `compare/compare.go:47-50`, `compare/compare.go:118`
- Each valid document already holds its parsed tree in `root`; `text` is that tree formatted — `tui/document.go:26`, `tui/document.go:46-48`
- `compareDocuments` first checks that both documents are valid, then passes their text to `CompareJSON` and handles an error that cannot occur — `tui/model.go:297-309`
- `sortKeys` changes the tree in place — `tui/document.go:82-88`
- `rawValue` copies a node's text at the time of the comparison — `compare/compare.go:140-145`
- Pane 3 uses `compare.DiffEntry`, a map by string kind, and `json.RawMessage` — `tui/differences.go:26`, `tui/differences.go:44`, `tui/differences.go:56-61`, `tui/differences.go:148-161`
- Code that branches on pane 3: `tui/model.go:156`, `tui/model.go:166-197`, `tui/model.go:222-225`, `tui/model.go:246`, `tui/model.go:267`, `tui/model.go:324-330`, `tui/search.go:70-75`, `tui/render.go:105-121`, `tui/render.go:165`
- `document.render` takes `focused`; `differences.render` does not — `tui/document.go:154`, `tui/differences.go:97`
- Tests in `tui/model_test.go` read internals such as `app.model.differences.scroll.top`, `app.model.differences.compared` and `paneSize(paneDifferences)` — `tui/model_test.go:585-590`, `tui/model_test.go:673`
- Comparing the trees gives the same result as parsing the formatted text again, because keys and literals are stored and written exactly as entered — `jsontree/parse.go:118-147`, `jsontree/format.go:110-155`

## Requirements
1. `compare.Documents` compares two parsed trees and returns the same differences, in the same order, as `CompareJSON` returned for the same documents. With no differences it returns an empty slice, not `nil`.
2. `compare.Documents` does not change the trees it receives.
3. Sorting the keys of a document after a comparison does not change the differences that are already shown. A test proves this for a difference whose value is an object with unsorted keys.
4. A `nil` value in a difference means absent, and JSON `null` is the text `null`. They stay distinguishable.
5. Pressing `Enter` with an empty or invalid document shows the same "Cannot compare: …" message as before. The "Comparison failed" branch is gone.
6. `CompareJSON`, `DiffEntry` and the JSON tags are gone. No code outside tests parses a document a second time in order to compare it.
7. All three panes implement one unexported interface in `tui`. It covers only what all of them do: title, draw, move by key, scroll by lines, find, and keep the position visible. The model uses it for those six actions without checking which pane is focused.
8. Edit, paste and sort still work only in panes 1 and 2, and do nothing in pane 3. One place in the code answers "is the focused pane a document?", and these actions use it.
9. Key sequences such as `]o` and `za` still do nothing in pane 3.
10. Every existing test in `tui/` still expects the same screen content. Tests in `compare/` keep their cases, except `TestCompareJSON_InvalidJSON`.

## Contracts
Uses from `01-rename-to-json-vizavi.md`: module path `github.com/milosavljevicoa/json-vizavi` and entry point `cmd/jvi/main.go`.

New API of package `compare`:

```go
type Kind string // the five constants keep their names and values

const (
	KindMissingInB    Kind = "missing_in_b"
	KindMissingInA    Kind = "missing_in_a"
	KindTypeMismatch  Kind = "type_mismatch"
	KindValueMismatch Kind = "value_mismatch"
	KindArrayMismatch Kind = "array_mismatch"
)

type Difference struct {
	Path   string
	Kind   Kind
	ValueA []byte // one-line JSON text; nil when absent
	ValueB []byte
}

func Documents(a, b *jsontree.Node) []Difference
```

`ValueA` and `ValueB` may stay `json.RawMessage` if that is simpler; `nil` must mean absent either way.

## Constraints / Non-goals
- Do not create a package, and do not rename `compare`, `jsontree` or `tui`.
- Do not put edit, paste or sort in the shared interface. Pane 3 would need empty methods for them.
- Do not merge the footer texts, the help and the key handling into one definition. The footer is shortened by hand to fit, so little would be gained.
- Do not change `compare/decimal.go` or the comparison rules.

## Architecture decisions
- **Differences hold copied text, not tree nodes.** `SortKeys` changes a tree in place, so a stored node would change results that are already on the screen.
- **`Documents` returns no error.** Its inputs are already parsed, so it cannot fail. Keeping an error would keep a branch that cannot run.
- **`TestCompareJSON_InvalidJSON` is removed, not converted.** Parsing errors belong to `jsontree`, whose tests cover them.
- **The interface is small and one document check stays.** An interface for everything was rejected, because only panes 1 and 2 can be edited.

## References
- **Example to copy**: `tui/scroller.go` for behaviour shared by the panes; `compare/compare_test.go` for the table tests and helpers.
- **Conventions**: `docs/glossary.md` for the names of domain concepts. Comments only where the code cannot explain itself, as in the existing files.

## Verification
- **Setup**: none.
- **Run**:
  - `go build ./... && go vet ./... && go test -count=1 ./...`
  - `gofmt -l .`
  - `grep -rnE 'CompareJSON|DiffEntry|Comparison failed' --include='*.go' .`
  - `git diff -- tui/*_test.go`
- **Done when**: the first command passes, including the new test for requirement 3; `gofmt` and `grep` print nothing; the diff of the `tui` tests changes no expected screen text.
- **Manual check**: build with `go build ./cmd/jvi` and run `./jvi`. Paste a document in panes 1 and 2, press `Enter`, search with `/` in each pane, zoom with `o`, sort a document with `s` and confirm that pane 3 does not change, then quit.
