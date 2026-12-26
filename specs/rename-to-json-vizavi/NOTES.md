# Notes

## Checks before implementation

Line numbers are from before spec 01.

- **References**: all files listed in both specs exist.
- **Temporary-directory prefix (spec 01): no test checks it.** The prefix is only at `tui/editor.go:44`. The tests check the `.json` suffix, the modes and the cleanup of `TMPDIR` (`tui/editor_test.go:31-40`, `tui/editor_test.go:51-62`). They pass with `jvi-` in a scratch copy, so no test needs a change for the prefix.
- **Comparing `root` equals parsing `text` again (spec 02): confirmed**, also after `sortKeys`.
  - `text` and `root` are always set together: `tui/document.go:46-48`; `sortKeys` rebuilds both: `tui/document.go:82-88`.
  - Keys and scalars are written as in the source: `jsontree/format.go:110-117`, `jsontree/format.go:148-155`. The parser stores that same text: `jsontree/parse.go:118-137`, `jsontree/parse.go:141-147`.
  - Empty containers have a non-nil empty `Children` both times: `jsontree/parse.go:80-88`, `jsontree/format.go:128-131`.
  - Formatting does not change the depth, so a tree within the limit (`jsontree/parse.go:77`) parses again.
  - Run in a scratch copy: 20,000 random document pairs, each unsorted, with A sorted and with both sorted, plus nesting of 9,999 and 10,000. Trees and differences were identical.
- **Copied values**: `jsontree.Compact` builds a new string (`jsontree/format.go:24-28`), so differences do not share memory with the tree. Keep this copy for spec 02, requirement 3.

### Watch out for
- Spec 01, requirement 9 is too strict as written: requirement 7 needs `/specs/json-comparer/` in `.gitignore`. That one match is expected, as "Done when" says.
- Spec 02, pane title: `document` has no title today; the model chooses it (`tui/render.go:105-114`). If it becomes a field of `document`, it is lost whenever the struct is replaced: `tui/document.go:35-56`, `tui/document.go:87`, `tui/model.go:291`. The zero value must also keep its title.
- Spec 02, key sequences: `scroller.handleKey` ignores keys it does not know (`tui/scroller.go:12-23`), so sending `]o` or `za` to pane 3 does nothing (requirement 9).
- Spec 02, "Code that branches on pane 3" omits the `focusedDocument() == nil` checks for sort and edit: `tui/model.go:156`, `tui/model.go:222-225`.

## Spec 01: done

- Module path: `github.com/milosavljevicoa/json-vizavi`. Import `.../compare`, `.../jsontree` and `.../tui` from it.
- Entry point: `cmd/jvi/main.go`; it only calls `tui.Run()`. Build with `go build ./cmd/jvi`, then delete the ignored root binary `jvi`.
- Editor temporary directory prefix: `jvi-` (`tui/editor.go:44`). Line numbers in `compare/`, `jsontree/` and `tui/` did not change.
- Trap: `./jvi < /dev/null` still opens `/dev/tty` when there is a controlling terminal. To see the `jvi:` error and exit code 1, start it in a new session, for example Python `subprocess.run(..., start_new_session=True)`.
- Interactive checks can run in `tmux` with `VISUAL` set to a small script. Always start it with its own socket and no config: `tmux -L <name> -f /dev/null`. Without `-f /dev/null`, the user's tmux-continuum plugin restores all their saved sessions into the test server.

## Spec 02: done

- `compare` API: `compare.Documents(a, b *jsontree.Node) []compare.Difference`, with `compare.Kind` and the five `Kind…` constants. Values are `[]byte`; `nil` means absent.
- Shared pane interface: `paneContent` in `tui/model.go` (`title`, `render`, `navigate`, `scrollBy`, `find`, `keepPositionVisible`). `*documentPane` and `*differences` implement it. `model.content(p)` returns the content of any pane.
- `documentPane` (`tui/document.go`) embeds `document` and holds the pane's name. Replace only the embedded `document`, never the whole `documentPane`, or the title is lost.
- `model.focusedDocument()` is the only answer to "is the focused pane a document?"; it returns `nil` for pane 3.
- To check that screens did not change: build the old commit from `git archive`, send the same keys to both binaries in `tmux`, and compare the `capture-pane -ep` output. Fill the panes with `tmux load-buffer` and `paste-buffer -p`, which leave the system clipboard alone.
