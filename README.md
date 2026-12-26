# json-vizavi

A terminal app for exploring two JSON documents and viewing their differences. Paste or edit a document in each pane, press `Enter`, and read the differences grouped by kind.

The command is `jvi`. The name is a phonetic spelling of "vis-à-vis": the two documents are face to face, like the panes.

It is a single binary. It saves nothing: the documents are lost when the app closes.

## Build and run

You need Go 1.26.4 or later.

```bash
go build ./cmd/jvi
./jvi
```

The app takes no command-line arguments. The terminal must be at least 60 columns by 15 rows.

## First comparison

1. Copy a JSON document, then press `p` in pane 1. Or press `e` to type it in your editor.
2. Press `2`, then fill pane 2 in the same way.
3. Press `Enter`. Pane 3 shows the differences.

## Screen

```
┏━ 1 Document A ━━━━━━━┓╭─ 2 Document B ───────╮
┃ {                    ┃│ {                    │
┃   "name": "Alice"    ┃│   "name": "Bob"      │
┃ }                    ┃│ }                    │
┗━━━━━━━━━━━━━━━━━━━━━━┛╰──────────────────────╯
╭─ 3 Differences ──────────────────────────────╮
│ Value Mismatch (1)                           │
│   name          A: "Alice"      B: "Bob"     │
╰──────────────────────────────────────────────╯
 keys and messages
```

The pane with the thick border has the focus and receives key presses. Long lines are cut with `…`. In panes 1 and 2, keys, strings, numbers and `true`/`false`/`null` have different colours.

## Keys

### Anywhere

| Key | Action |
|---|---|
| `?` | Open or close the list of all keys; `q` and `Esc` also close it |
| `1` / `2` / `3` | Focus that pane; while zoomed, show that pane |
| `o` | Zoom the focused pane to the full screen, or leave zoom |
| `q` or `Esc` | Leave zoom |
| `q` | Quit when not zoomed; asks first if a document has content (`y` quits, `n` cancels) |
| `Ctrl+C` | Quit immediately |
| `/` | Search in the focused pane: type text, then `Enter` to search or `Esc` to cancel |
| `n` / `N` | Next or previous match |
| `Enter` | Compare the documents and go to pane 3 |
| `j` / `k` | Next or previous line |
| `Ctrl+D` / `Ctrl+U` | Half a page down or up |
| `g` / `G` | Top or bottom |

### Documents (panes 1 and 2)

| Key | Action |
|---|---|
| `e` | Edit in the external editor |
| `p` | Replace the document with the clipboard text; a normal terminal paste does the same |
| `s` | Sort the keys of every object |
| `]o` / `[o` | Next or previous object or array |
| `]s` / `[s` | Next or previous sibling |
| `[p` | Parent |
| `za` | Toggle fold |
| `zo` / `zc` | Unfold or fold |
| `zR` / `zM` | Unfold or fold all |

## Search

- Search ignores letter case and wraps around at the end.
- In panes 1 and 2 the cursor moves to the matching line, and folded content opens if the match is inside it.
- In pane 3 the matching line is highlighted. The match can be in a part of the line that is cut with `…`.
- `n` and `N` repeat the last search in the pane that has the focus.

## Documents

- The editor is `$VISUAL`, then `$EDITOR`, then `vi`. The value can have arguments, for example `code --wait`. An editor with its own window needs such a "wait" option.
- If the editor exits with an error, such as `:cq` in Vim, the document does not change.
- A valid document is formatted with a 2-space indent. Key order and the way numbers are written do not change.
- An invalid document keeps its text and shows the error with its line and column. Press `e` to fix it. It cannot be folded, sorted or compared.
- An object that repeats a key is invalid.

## Comparison rules

- Key order in objects does not matter. Element order in arrays does: elements are compared by index.
- Numbers are compared by exact value. `1` equals `1.0`, and long numbers that differ in any digit are different.
- `null` and an absent value are different. An absent value shows as `(absent)`.
- Paths use dots for keys and brackets for array indexes, for example `user.tags[2]`. The top-level value shows as `(root)`.

| Group | Meaning |
|---|---|
| Missing in B | The key or array element is only in document A |
| Missing in A | The key or array element is only in document B |
| Type Mismatch | The values have different JSON types |
| Value Mismatch | The values have the same type but are not equal |
| Array Mismatch | The array elements at the same index have different types or values |

A comparison runs only when you press `Enter`. If you then change a document by editing or pasting, the old differences stay visible and are marked "outdated, press Enter". Sorting keys does not mark them.

## Code

- `cmd/jvi/`: the entry point of the command
- `jsontree/`: parsing, formatting, key sorting, folding and navigation
- `compare/`: finding differences
- `tui/`: the terminal interface

Run the tests with `go test ./...`.

## License

[MIT](LICENSE)
