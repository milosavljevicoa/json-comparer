---
status: done
completed: 2026-12-26
---

# rename-to-json-vizavi

**Goal**: rename the project from `json-comparer` to `json-vizavi` and its command to `jvi`, make the module path installable with Go, and add a license, without changing what the app does.

## Current state
- The module is `json-comparer` — `go.mod:1`
- The entry point is in the repository root; its doc comment, import and stderr prefix use the old name — `main.go:1`, `main.go:9`, `main.go:14`
- The README title is "JSON Comparer" and it builds with `go build -o comparer .` — `README.md:1`, `README.md:12-13`
- The README's "Code" section lists `jsontree/`, `compare/` and `tui/` — end of `README.md`
- The ignore rules `comparer` and `json-comparer` match at any depth, so the second one also hides `specs/json-comparer/` — `.gitignore:2-3`
- The external editor's temporary directory has the prefix `json-comparer-` — `tui/editor.go:44`
- Imports of the old module path are in `main.go`, `compare/compare.go`, `compare/compare_test.go`, `jsontree/parse_test.go`, `jsontree/format_test.go`, `jsontree/view_test.go`, `tui/differences.go`, `tui/document.go` and `tui/model.go` — `compare/compare.go:9`, `tui/model.go:13`
- An ignored build artifact, `comparer`, is in the repository root — `.gitignore:2`
- No test checks the temporary-directory prefix — `tui/editor_test.go:31-40`, `tui/editor_test.go:51-62`

## Requirements
1. The module path is `github.com/milosavljevicoa/json-vizavi`, and every internal import uses it.
2. The entry point is `cmd/jvi/main.go`. There is no `main.go` in the root. `go build ./cmd/jvi` creates a binary named `jvi`.
3. If the app cannot run, stderr shows the error with the prefix `jvi:` and the exit code is 1, as before.
4. The external editor's temporary directory has the prefix `jvi-`.
5. The README title is `json-vizavi`. The README names the command `jvi`, explains the name in one sentence, gives the build steps `go build ./cmd/jvi` and `./jvi`, lists `cmd/jvi/` in the "Code" section, and mentions the MIT license. The rest of its text is unchanged.
6. `LICENSE` has the standard MIT text with `Copyright (c) 2026 milosavljevicoa`.
7. Git ignores the root binary `jvi` and the folder `specs/json-comparer/`, and does not ignore `cmd/jvi/main.go`. The rules `comparer` and `json-comparer` are gone.
8. The `comparer` binary in the root is deleted.
9. The old name does not appear outside `specs/`, `.git/` and `.claude/`, except in the `/specs/json-comparer/` ignore rule.

## Contracts
Provides to `02-compare-parsed-trees-and-unify-panes.md`:
- Module path `github.com/milosavljevicoa/json-vizavi`; packages `compare`, `jsontree` and `tui` directly below it
- Entry point `cmd/jvi/main.go`

## Constraints / Non-goals
- Do not add a `go install` line to the README. It cannot work until the GitHub repository is renamed and pushed, which is not part of this work.
- Do not rename the packages `compare`, `jsontree` and `tui`.
- Do not change dependencies or their versions.
- Do not edit `.claude/`. It holds local settings and skills.

## Architecture decisions
- **The entry point is in `cmd/jvi/`, not the root.** `go install` names a command after the last element of its package path, so a root `main.go` would install as `json-vizavi` instead of `jvi`.
- **The ignore rules start with `/`.** A plain `jvi` rule would also hide the source folder `cmd/jvi/`.
- **There is an explicit rule for `/specs/json-comparer/`.** The folder is hidden today only as a side effect of the old `json-comparer` rule, and it must stay hidden.

## References
- **Example to copy**: the current `main.go`; move it with `git mv` and change only the names.
- **Conventions**: `README.md` for tone and formatting.

## Verification
- **Setup**: none.
- **Run**:
  - `go build ./... && go vet ./... && go test ./...`
  - `gofmt -l .`
  - `go build ./cmd/jvi && ls -l jvi && git status --short --ignored`
  - `git check-ignore -v jvi specs/json-comparer/plan.md`
  - `git check-ignore cmd/jvi/main.go`
  - `grep -rniE 'json-comparer|json comparer|\bcomparer\b' . --exclude-dir=specs --exclude-dir=.git --exclude-dir=.claude --exclude=jvi`
  - `./jvi < /dev/null` in an environment without a terminal, to see the error prefix and exit code
- **Done when**: the first command passes; `gofmt` prints nothing; the binary `jvi` exists and is ignored; the first `check-ignore` lists both paths; the second prints nothing; the `grep` matches only the `/specs/json-comparer/` rule in `.gitignore`. Delete the built `jvi` afterwards.
- **Manual check**: start `./jvi` in a terminal, press `e` and confirm that the editor opens a file in a directory that starts with `jvi-`. If the app cannot be made to fail without a terminal, check the stderr prefix by reading `cmd/jvi/main.go`.
