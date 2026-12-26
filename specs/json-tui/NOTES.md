# Notes: JSON comparer TUI

Findings passed between the agents that implement these specs. This is not a spec.

## Exploration

Checked 2026-12-26 with go1.27.5 on macOS. Items marked *(ran)* were compiled and run in a throwaway module, some through a real pseudo-terminal. Source prefixes, all under the Go module cache:
- `tea/` = `charm.land/bubbletea/v2@v2.4.1/`
- `lg/` = `charm.land/lipgloss/v2@v2.1.1/`
- `uv/` = `github.com/charmbracelet/ultraviolet@v0.0.0-20261204153200-39a299002c94/`

### Read this first: findings that affect requirements
1. **Terminal paste can contain `\r` line breaks (03 R14–R16).** `PasteMsg.Content` keeps `\r` and `\r\n` as received *(ran)*. Many terminals send `\r` for a pasted newline (not checked per terminal). Convert `\r\n` and `\r` to `\n` before parsing; otherwise error lines and the invalid-text display can be wrong.
2. **Bubble Tea alters some pasted text before the app sees it (03 R14, R16).** Escape sequences, invalid UTF-8 and a literal U+FFFD are dropped *(ran for `ESC[31m` and U+FFFD)*: `uv/terminal_reader.go:320-328`, `uv/terminal_reader.go:357-363`. The app cannot restore them. Paste with `p` and the editor do not use this path.
3. **The libraries do not make control characters safe (03 R28).** Lip Gloss `Render` passes ESC and BEL through, and Bubble Tea sent a raw U+009B (C1 CSI) to the terminal *(ran)*. U+007F–U+009F are legal unescaped in JSON strings, so valid documents are affected too. Replace C0, DEL and C1 characters in all document-derived text: panes, paths, values and messages.
4. **Lip Gloss has no public truncation with `…` (03 R4).** `MaxWidth` cuts with no tail: `lg/style.go:522-531`. `ansi.Truncate(s, w, "…")` works, but importing `github.com/charmbracelet/x/ansi` makes it a fourth direct dependency *(ran)*, which the feature README forbids. This stays within the rule *(ran)*: if `lipgloss.Width(s) > w`, use `lipgloss.NewStyle().MaxWidth(w-1).Render(s) + "…"`. Replace tabs first: `Width("\t")` is 0 but `Render` makes 4 spaces.
5. **Very long lines are slow to cut (03 R29).** Cutting one 5 MB line took about 135 ms *(ran)*. An invalid minified document is one such line. Shorten the line by characters before measuring it.
6. **An empty clipboard is not an error on macOS (03 R14).** `ReadAll` returns `pbpaste` output as is, so check for `""` as well: `github.com/atotto/clipboard@v0.1.4/clipboard_darwin.go`.
7. **`specs/json-comparer/` is ignored by git.** `.gitignore:3` (`json-comparer`) matches it, so it is untracked and will not be committed, although the specs call it kept history. `/json-comparer` would match only the root binary. No spec covers this change.

### Repo and spec citations
- Every file in the `## References` sections exists. All `file:line` citations in `## Current state` are correct.
- Port changes are **not committed**: `README.md:61` and `main.go:18` changed from 5060 to 8090 in the working tree. `README.md:68` still says 5060. Spec 03 rewrites or removes all of these lines.
- `docs/`, `specs/json-tui/` and `.claude/skills/` are untracked.
- The behaviour claims in spec 02 hold *(ran)*: the two long numbers give no difference, and `[1]` vs `[1,null]` gives nil on both sides.
- `encoding/json` accepts depth 10,000 and rejects 10,001 *(ran)*.
- `compare/compare_test.go:136` and `:139` compare values with `!=`. This will not compile once the fields are `json.RawMessage` (a slice), so the test helper must change as well as the table.
- `encoding/json` decodes every lone surrogate to U+FFFD *(ran)*: `"\ud800"` equals `"\ud801"`. If `jsontree` decodes the same way, such keys count as duplicates (01 R4) and such strings as equal (02 R3).

### Go version
- Bubble Tea and Lip Gloss need go 1.26.0 (`tea/go.mod`, `lg/go.mod:5`). `go.mod:3` has 1.26.4, and `go mod tidy` left it unchanged *(ran)*. The clipboard module sets no minimum.

### Bubble Tea v2 (`tea "charm.land/bubbletea/v2"`)
- **Model**: `Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, `View() tea.View`: `tea/tea.go:66`. Build the view with `tea.NewView(string)`; the text is in `View.Content`: `tea/tea.go:89`, `tea/tea.go:97`.
- **Alternate screen**: set `v.AltScreen = true` in `View()`: `tea/tea.go:216`. The v1 option `WithAltScreen` is gone: `tea/UPGRADE_GUIDE_V2.md:293`.
- **Run**: `tea.NewProgram(model, opts...).Run() (tea.Model, error)`: `tea/tea.go:708`, `tea/tea.go:1192`.
- **Quit**: return `tea.Quit` as the command, without calling it: `tea/tea.go:668`. `Ctrl+C` arrives as a key press, so the app must handle it. An external SIGINT makes `Run` return `tea.ErrInterrupted`: `tea/tea.go:59`.
- **Keys**: use `tea.KeyPressMsg` and `msg.String()`: `tea/key.go:191`. `tea.KeyMsg` is now an interface that also covers releases: `tea/key.go:259`. Strings seen *(ran)*: `]`, `[`, `enter`, `esc`, `ctrl+c`, `G`, `g`, `z`, `1`, `space`. In tests: `tea.KeyPressMsg{Code: 'j', Text: "j"}` or `tea.KeyPressMsg{Code: tea.KeyEnter}`.
- **Window size**: `tea.WindowSizeMsg{Width, Height}`, sent at start and on each resize: `tea/screen.go:7`. It is also sent after an external process, sometimes before that process's callback message *(ran)*.
- **Paste**: `tea.PasteMsg{Content string}`, one message per paste: `tea/paste.go:5`. Bracketed paste is on by default; `View.DisableBracketedPasteMode` turns it off: `tea/tea.go:228`, `tea/cursed_renderer.go:524`. A 5 MB paste arrived whole *(ran)*.
- **External process**: `tea.ExecProcess(*exec.Cmd, func(error) tea.Msg) tea.Cmd`: `tea/exec.go:54`, `tea/exec.go:60`. It restores the screen afterwards, and later keys arrived normally *(ran)*. A non-zero exit gives `*exec.ExitError`; a missing program gives a start error *(ran)*. After a successful exit, the error can still be non-nil if the terminal could not be restored: `tea/exec.go:145-149`.

### Lip Gloss v2
- **Borders**: `NewStyle().Border(lipgloss.RoundedBorder())` and `.BorderForeground(lipgloss.Color("12"))`: `lg/set.go:490`, `lg/set.go:567`, `lg/borders.go:228`, `lg/color.go:68`.
- **Size includes the border**: `Width(20).Height(5)` renders 20×5 *(ran)*; `lg/style.go:409-411`. The content area is `w - GetHorizontalFrameSize()` by `h - GetVerticalFrameSize()`.
- **Width wraps and Height is only a minimum**: 20 short lines in `Height(5)` rendered 23 rows *(ran)*. Cut lines and limit their number before rendering.
- **Join**: `JoinHorizontal(lipgloss.Top, ...)` and `JoinVertical(lipgloss.Left, ...)`: `lg/join.go:28`, `lg/join.go:116`.
- **Measure**: `lipgloss.Width(s)` counts terminal cells, ignores ANSI codes and handles wide characters: `lg/size.go:15`.

### Clipboard
- `clipboard.ReadAll() (string, error)`, `clipboard.WriteAll(string) error`, `clipboard.Unsupported bool`: `github.com/atotto/clipboard@v0.1.4/clipboard.go`. Compiled only; the real clipboard was not read or written.

## Spec 01: `jsontree` package
- **Files**: `jsontree/node.go`, `parse.go`, `decode.go`, `format.go`, `view.go`, plus tests. All contract names are as specified.
- **Extra field**: `Node.KeyLiteral` is the key's exact source text, with quotes. `Format`, `Compact` and `View` print it, not `Key`, so hand-built nodes need it. Prefer `Parse` in tests.
- **Decoding strings (02 R3)**: `Node.Literal` of a string is not decoded. The unexported `decodeString(literal string) string` in `jsontree/decode.go` does this; export it if spec 02 needs it. Do not use `encoding/json` for it: that turns all lone surrogates into U+FFFD, so different strings compare as equal.
- **`Key` may be invalid UTF-8**: lone surrogates decode to their three-byte form (`"\ud800"` gives `ED A0 80`), and invalid UTF-8 in the source is kept as is. Clean paths rune by rune before drawing them.
- **Error text**: `ParseError.Error()` is `line L, column C: msg`. Characters and keys in `Msg` are quoted with `%q`, so it has no raw control characters, but a duplicate key makes `Msg` as long as the key. Only `\n` starts a new line (see finding 1).
- **Views do not follow tree changes**: after `SortKeys`, call `NewView` again.
- **Raw text in `Line(i)`**: it can contain U+007F–U+009F and can be megabytes long (see findings 3 and 5).
- **Speed** (M3 Pro, about 5 MB): parse, new view and `Format` together take about 80 ms; one fold with 2.5 million lines takes about 5 ms.

## Spec 02: `compare` package
- **Files**: `compare/compare.go` (`CompareJSON`, `DiffEntry`, `Kind*`), `compare/decimal.go` (exact number equality), `compare/compare_test.go`.
- **String decoder is now exported**: `jsontree.DecodeString(literal string) string`. It replaces the unexported `decodeString` named in the spec 01 entry.
- **`DiffEntry.Path` is raw text**: it is built from decoded keys, so it can contain newlines, control characters and invalid UTF-8. `ValueA` and `ValueB` keep the source spelling, contain no line breaks, can be megabytes long and can contain U+007F–U+009F. Clean and shorten all three before drawing (see findings 3 and 5).
- **Paths are not unique identifiers**: `{"a.b":1}` and `{"a":{"b":1}}` give the same path. Identify a difference by its index in the slice.
- **Absent vs `null`**: test `entry.ValueA == nil`. After `json.Marshal`, both become `null`.
- **Trap, long exponents**: `big.Int.SetString` is quadratic (11 s for 5 million digits), so `decimal.go` adds to the exponent as text.
- **Trap, deep nesting**: building a path string per node is slow for deep documents, so one shared buffer holds the current path.

## Spec 03: `tui` package
- **Files**: `tui/model.go` (state and keys; `Run() error` is the only export), `render.go` (layout, frames, footer), `document.go` (panes 1 and 2), `differences.go` (pane 3), `scroller.go`, `editor.go`, `text.go`, plus tests. `main.go` only calls `tui.Run`.
- **Fakes**: `newModel(openEditor editorFunc, readClipboard func() (string, error))`. `testApp` in `tui/model_test.go` drives the model with fakes, e.g. `app.press("jzc enter")`.
- **Drawing document text**: always use `fitWidth` (`tui/text.go`). It replaces control characters, limits how much of a huge line is measured, and cuts with `…`.
- **Editor**: runs through `sh -c '<editor> "$1"'`, so quoted paths and arguments work. A missing program is exit status 127, not a start error. The file is in its own temporary directory, so the editor's backup files are deleted too.
- **Trap, final newline**: Vim adds a newline on `:wq` even without an edit, so one added newline counts as "not changed".
- **Trap, `MaxWidth(0)`**: it means "no limit", not "zero width".
- **Trap, tests**: strip styles with a regular expression. Importing `x/ansi`, even in a test, makes it a direct dependency.
- **Trap, tmux captures**: Bubble Tea moves the cursor with tabs, so `capture-pane` can show tabs inside a pane. This is not a layout error.
- **Choices the spec left open**: whitespace-only text counts as empty; pane 3 puts each difference on one line with three equal columns, so long paths and values are cut even when zoomed.
