---
status: done
completed: 2026-12-26
depends-on: 02-compare-documents-exactly.md
---

# replace-web-app-with-tui

**Goal**: Replace the web app with a three-pane terminal app for entering two JSON documents, exploring them and viewing their differences.

## Domain
- **Document A / document B**: the JSON in pane 1 and pane 2. Each is empty, valid or invalid.
- **Focused pane**: the one pane that receives key presses.
- **Zoom**: showing the focused pane on the full screen. "Opening" a pane means zooming it, not loading a file.
- **Outdated differences**: results from before document A or B last changed through an edit or a paste.

## Current state
- `main.go` embeds `static/` and serves it over HTTP together with a `/compare` handler. The port flag is at `main.go:18`.
- `static/` holds `app.js`, `index.html` and `style.css`. `static/app.js` defines the kind order, the kind labels and the `(root)` label for an empty path.
- `README.md` describes the web app.
- The project has no dependencies and no terminal code: `go.mod`.
- `README.md` and `main.go` had uncommitted port changes when this spec was written. **Unverified:** whether they have been committed since.
- `charm.land/bubbletea/v2` (v2.4.1), `charm.land/lipgloss/v2` (v2.1.1) and `github.com/atotto/clipboard` (v0.1.4) are available from the module proxy.
- **Unverified:** the exact Bubble Tea v2 names for running an external process, terminal paste messages and the alternate screen. Check the v2 documentation, because v1 examples differ.

## Requirements

**Layout**
1. The app fills the terminal. Panes 1 and 2 sit side by side in the top 60% of the height. Pane 3 spans the full width of the remaining 40%. A one-line footer shows the available keys and messages.
2. The focused pane is visually distinct. The app starts with pane 1 focused and all panes empty.
3. An empty document pane shows a hint: `e` to edit, `p` to paste.
4. Long lines are cut with `…`. Every pane scrolls to keep its cursor or position visible.
5. Resizing redraws the layout. Below 60 columns or 15 rows, the app shows "terminal too small" and recovers when enlarged, with no content lost.

**Focus, zoom and quitting**

6. `1`, `2` and `3` focus that pane. While zoomed, they switch which pane is zoomed.
7. `o` zooms the focused pane. `q` or `Esc` leaves zoom.
8. In the normal layout, `q` quits. If either document has content, it first asks `Quit? y/n`: `y` quits and `n` cancels.
9. `Ctrl+C` quits immediately from anywhere in the app.

**Entering JSON, panes 1 and 2 only**

10. `e` opens the document in the external editor. When the editor exits successfully, the saved text replaces the document. Saving empty text makes it empty.
11. The editor is `$VISUAL`, then `$EDITOR`, then `vi`. Values with arguments, such as `code --wait`, work.
12. The temporary file ends in `.json`, is readable only by the user, and is deleted afterwards, including after errors.
13. If the editor cannot start or exits with an error, such as `:cq` in nvim, the document stays unchanged and the footer shows the error.
14. `p` replaces the whole document with the clipboard text. A normal terminal paste does the same with the pasted text. If the clipboard is empty or unavailable, the document stays unchanged and the footer shows the error.
15. A valid document is reformatted with a 2-space indent, both in the pane and when opened with `e`. Key order and number spelling do not change.
16. An invalid document keeps its exact text. The pane shows that text with the error message, line and column, and `e` reopens the same text. `j`, `k`, `g` and `G` still scroll it. Folding, structural navigation and sorting do nothing.
17. `s` sorts the keys of a valid document at every depth. This changes the document, so `e` opens the sorted version.
18. Folds reset after an edit, a paste or a sort.

**Navigation in panes 1 and 2**

19. These keys work on valid documents:

| Key | Action |
|---|---|
| `j` / `k` | Next or previous line |
| `g` / `G` | Top or bottom |
| `]o` / `[o` | Next or previous object or array, at any visible depth |
| `]s` / `[s` | Next or previous sibling |
| `[p` | Parent |
| `za` | Toggle fold |
| `zo` / `zc` | Unfold or fold |
| `zR` / `zM` | Unfold or fold all |

20. An unknown key after `[`, `]` or `z` cancels the sequence and does nothing else. The `o` in `zo`, `]o` and `[o` never zooms.

**Comparison and pane 3**

21. `Enter` in any pane compares the documents and moves focus to pane 3. While zoomed, pane 3 becomes the zoomed pane.
22. If either document is empty or invalid, `Enter` runs nothing, focus stays, and the footer names each pane with a problem.
23. Pane 3 lists differences in coloured groups, in this order: Missing in B, Missing in A, Type Mismatch, Value Mismatch, Array Mismatch. Empty groups are not shown. Order within a group is the order `CompareJSON` returns.
24. Each difference shows its path, A value and B value. An empty path shows as `(root)`. An absent value is visibly different from `null`.
25. With no differences, pane 3 shows "No differences found."
26. Changing a document by edit or paste keeps the old differences visible, marked "outdated, press Enter". Closing the editor without changing the text does not mark them, and neither does sorting keys. A new comparison clears the mark.
27. In pane 3, `j`, `k`, `g` and `G` scroll and `o` zooms. `e`, `p`, `s`, terminal paste, folding and structural navigation do nothing.

**Safety and performance**

28. Control characters in a document are never sent to the terminal as control codes.
29. Moving, folding and scrolling stay responsive with a 5 MB document in each pane.

**Removing the web app**

30. `static/`, the HTTP server, the `/compare` handler and `--port` are gone. Running the binary starts the TUI, with no command-line arguments.
31. The project `README.md` describes the TUI: build, run, all keys and the comparison rules.

## Contracts
Uses from package `json-comparer/jsontree`:
- `Parse(text string) (*Node, error)`, whose error is a `*ParseError` with `Line`, `Column` and `Msg`
- `Format(n *Node) string` and `SortKeys(n *Node)`
- `NewView(root *Node) *View`, with `Len`, `Line(i)`, `Cursor`, `MoveBy(delta)`, `Top`, `Bottom`, `NextContainer`, `PrevContainer`, `NextSibling`, `PrevSibling`, `Parent`, `Toggle`, `Fold`, `Unfold`, `FoldAll` and `UnfoldAll`

Uses from package `json-comparer/compare`:
- `CompareJSON(a, b string) ([]DiffEntry, error)`
- `DiffEntry` with `Path`, `Kind`, and `ValueA` and `ValueB` as `json.RawMessage`, nil when absent
- `KindMissingInB`, `KindMissingInA`, `KindTypeMismatch`, `KindValueMismatch`, `KindArrayMismatch`

## Constraints / Non-goals
- No built-in text editor. `e` always uses the external one.
- No file arguments, saving, exporting, search, mouse support, configurable keys, themes or undo.
- No jumping from a difference to its place in panes 1 and 2. The user wants to try a simple pane 3 first.
- No automatic comparison. It runs only on `Enter`.
- Do not edit `specs/json-comparer/`; it is kept as history.

## Architecture decisions
- An external editor was chosen over a built-in one because it gives full nvim editing and reliable large pastes with much less code. The editor covering the whole screen is accepted.
- Bubble Tea was chosen over tview because its update function can be tested without a terminal and it can suspend itself to run the editor. Custom folding and navigation would also work against tview's ready-made widgets.
- The web app is removed, not kept behind a flag, because the TUI replaces it completely.
- Terminal code goes in a new `tui` package. `main.go` only starts it.
- Editor and clipboard access must be replaceable in tests, so that tests never open a real editor or touch the user's clipboard.
- Draw only visible lines. Rendering a whole 5 MB document on every key press would be too slow.

## References
- **Example to copy**: `static/app.js` for kind order, labels and the `(root)` label. Read it before deleting it.
- **Conventions**: table-driven tests as in `compare/compare_test.go`. Test the TUI by sending it key messages and checking its state and output.
- Terms and rules: `docs/glossary.md`, `docs/document.md`, `docs/comparison.md`.

## Verification
- **Setup**: network access to download the Go modules. No services.
- **Run**: `go mod tidy && go build ./... && go vet ./... && go test ./...`
- **Done when**: all commands pass; tests in `tui/` cover requirements 1–28, using fake editor and clipboard access where needed; `static/` does not exist; and no Go file imports `net/http`.
- **Manual check**, in a real terminal:
  - Edit with nvim, save, and see the result. Repeat with `:cq` and see no change. Confirm that the temporary file is gone (10–13).
  - Paste with `p` and with `Cmd+V` (14).
  - Zoom and resize, including below 60×15 (1, 5–7).
  - Compare two documents and check that the colours and groups are readable (23–24).
  - Load a 5 MB document in each pane, then move, fold and scroll with no noticeable lag (29).
  - Follow the new `README.md` from build to first comparison (30–31).
