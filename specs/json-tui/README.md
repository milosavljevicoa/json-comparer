# JSON comparer TUI

This feature replaces the web version of json-comparer with a terminal app. It is a personal developer tool: the user wants to paste or edit two JSON documents, explore their structure and see the differences without leaving the terminal. There is no ticket and no deadline. The first version of the difference pane is deliberately simple, because the user will refine it after using it.

## Specs (run in order)
1. [01-parse-and-fold-json.md](01-parse-and-fold-json.md) — New `jsontree` package: order-preserving parsing, formatting, key sorting, folding and navigation
2. [02-compare-documents-exactly.md](02-compare-documents-exactly.md) — Engine fixes: exact numbers, clear missing array elements, stable order
3. [03-replace-web-app-with-tui.md](03-replace-web-app-with-tui.md) — Three-pane TUI; removes the web app and rewrites the project `README.md`

## Feature-wide constraints
- `go build ./... && go vet ./... && go test ./...` passes after every spec. The web app must therefore still compile until spec 03 removes it.
- The only new direct dependencies are Bubble Tea v2, Lip Gloss v2 and `github.com/atotto/clipboard`. All three are added in spec 03; specs 01 and 02 use the standard library only.
- Nothing is saved between runs, and the app takes no command-line arguments.
- The app must stay responsive with 5 MB documents.
- Out of scope: saving to file, exporting differences, search, mouse support, configurable keys, themes, ignore rules, order-insensitive arrays, and formats other than JSON.
- `specs/json-comparer/` describes the old web app. Keep it as history; do not follow or edit it.
