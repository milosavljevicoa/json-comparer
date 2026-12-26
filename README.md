# json-vizavi

Compare two JSON documents side by side in your terminal. The command is `jvi`, and the name is a phonetic spelling of "vis-à-vis" (face to face).

![jvi comparing two JSON documents, with their differences grouped by kind](docs/screenshot.png)

## Install

You need Go 1.26.4 or later.

```bash
go install github.com/milosavljevicoa/json-vizavi/cmd/jvi@latest
```

Go puts `jvi` in `~/go/bin` by default, so that folder must be on your `PATH`.

Or build it from a clone of this repository:

```bash
go build ./cmd/jvi
./jvi
```

## Usage

1. Run `jvi`. The terminal must be at least 60 columns by 15 rows.
2. Press `p` to paste a JSON document into pane 1, or `e` to write it in your editor.
3. Press `2` and fill pane 2 in the same way.
4. Press `Enter` to see the differences in pane 3.

After you change a document, press `Enter` again to update the differences. Nothing is saved when you quit.

The editor is `$VISUAL`, then `$EDITOR`, then `vi`. An editor with its own window needs a "wait" option, for example `code --wait`.

## Keys

| Anywhere | |
|---|---|
| `1` / `2` / `3` | Focus a pane |
| `Enter` | Compare |
| `j` / `k` | Next or previous line |
| `Ctrl+D` / `Ctrl+U` | Half a page down or up |
| `g` / `G` | Top or bottom |
| `/`, then `n` / `N` | Search, then next or previous match |
| `o` | Zoom the focused pane, or leave zoom |
| `?` | Show all keys |
| `q` | Leave zoom, or quit |
| `Ctrl+C` | Quit immediately |

| In a document | |
|---|---|
| `e` | Edit in your editor |
| `p` | Paste from the clipboard, replacing the document |
| `s` | Sort the keys of every object |
| `]o` / `[o` | Next or previous object or array |
| `]s` / `[s` | Next or previous sibling |
| `[p` | Parent |
| `za` / `zo` / `zc` | Toggle, open or close a fold |
| `zR` / `zM` | Open or close all folds |

## How documents are compared

- The order of keys in an object does not matter. Array elements are compared by index.
- Numbers are compared by exact value: `1` equals `1.0`, and long numbers are never rounded.
- `null` and an absent value are different.
- An object that repeats a key is invalid.

| Group | Meaning |
|---|---|
| Missing in B | Only document A has the key or array element |
| Missing in A | Only document B has the key or array element |
| Type Mismatch | The values have different JSON types |
| Value Mismatch | The values have the same type but are not equal |
| Array Mismatch | Array elements at the same index have different types or values |

## License

[MIT](LICENSE)
