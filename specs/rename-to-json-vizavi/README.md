# Rename to json-vizavi

The project started as a small web app and is now a terminal app, so the name `json-comparer` no longer describes it. The new name is `json-vizavi`, with the command `jvi`: a phonetic "vis-à-vis", face to face like the two document panes. The rename also prepares the project for sharing, and the refactoring gives future features a cleaner base. There is no ticket and no deadline.

## Specs (run in order)
1. [01-rename-to-json-vizavi.md](01-rename-to-json-vizavi.md) — Rename the project and command, move the entry point to `cmd/jvi/`, add the MIT license
2. [02-compare-parsed-trees-and-unify-panes.md](02-compare-parsed-trees-and-unify-panes.md) — Compare parsed trees directly, clean up the `compare` API, give the three panes one small shared interface

## Feature-wide constraints
- Behaviour and screen output stay identical. Only the name changes.
- After every spec, `go build ./... && go vet ./... && go test ./...` passes and `gofmt -l .` prints nothing.
- Tests in `tui/` may change import paths, internal names and the temporary-directory prefix, but never what they expect on screen.
- Work directly on `main`, with one local commit per spec. No branches, pull requests, pushes or tags.
- Do not edit, delete or commit anything in `specs/json-comparer/` or `specs/json-tui/`, even where they use the old name. They are history. `specs/json-comparer/` stays ignored by git.
- Out of scope: new features, a single shared definition of the keys, a test of the key list, prebuilt binaries, Homebrew, renaming the GitHub repository or changing its description, and renaming the local folder.
