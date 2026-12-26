---
status: done
completed: 2026-12-26
depends-on: 01-parse-and-fold-json.md
---

# compare-documents-exactly

**Goal**: Make comparison results correct and repeatable. Today, different long numbers can compare as equal, extra array elements can be ambiguous, and the order of results can change between runs.

## Domain
- **Document A / document B**: the two JSON texts being compared.
- **Difference**: one place where A and B do not match, identified by a path and a kind.
- **Missing**: the key or array element is absent. This is not the same as a value of `null`.

## Current state
- `CompareJSON` parses both inputs with `json.Unmarshal`, so numbers become `float64`: `compare/compare.go:30`, `compare/compare.go:33`. As a result, `9007199254740993` and `9007199254740992` compare as equal (confirmed by running it).
- Object keys are visited by looping over Go maps, so the order is not fixed: `compare/compare.go:64`, `compare/compare.go:79`.
- Extra array elements get the kind `array_mismatch`: `compare/compare.go:106`, `compare/compare.go:115`. `[1]` vs `[1,null]` therefore reports `null` on both sides (confirmed by running it).
- Two differing scalars at the same array index also get `array_mismatch`: `compare/compare.go:131`.
- Existing tests expect `float64` values, and `array_different_lengths` expects `array_mismatch`: `compare/compare_test.go:74`, `compare/compare_test.go:78`.
- `main.go` calls `CompareJSON` and sends the result as JSON to the web page.

## Requirements
1. Numbers compare by exact mathematical value. `1`, `1.0` and `10e-1` are equal, and so are `0` and `-0`. Long numbers that differ in any digit are different.
2. Numbers with huge exponents, such as `1e999999999`, compare quickly and without large memory use.
3. Strings compare by decoded value, so `"A"` equals `"\u0041"`.
4. An array element present only in B has kind `missing_in_a`. One present only in A has kind `missing_in_b`.
5. Two array elements at the same index that differ as scalars, or differ in type, still have kind `array_mismatch`.
6. Outside arrays, the current rules stay: different types, including `null` against anything else, are `type_mismatch`; same-type scalars with different values are `value_mismatch`.
7. Object key order never creates a difference. Array order does.
8. Results have a fixed order. In each object, A's keys come first in A's order, with nested differences in place, followed by keys found only in B in B's order. Arrays go by index.
9. An absent side has a nil `ValueA` or `ValueB`. A present `null` has the text `null`.
10. Path format does not change: `user.address.city`, `items[2]`, and an empty string for the root.
11. No differences gives an empty, non-nil slice.
12. Invalid input returns an error starting with `parsing JSON A: ` or `parsing JSON B: ` that wraps the `*jsontree.ParseError`. A is checked first.

## Contracts
Uses from spec 01, package `json-comparer/jsontree`:
- `Parse(text string) (*Node, error)`, whose error is a `*ParseError` with `Line`, `Column` and `Msg`
- `Compact(n *Node) string`
- `Node` with `Kind`, `Key`, `Literal` and `Children`

Provides to spec 03, package `json-comparer/compare`:

```go
type DiffEntry struct {
	Path   string          `json:"path"`
	Kind   string          `json:"kind"`
	ValueA json.RawMessage `json:"valueA"` // one-line JSON text; nil when absent
	ValueB json.RawMessage `json:"valueB"`
}

func CompareJSON(a, b string) ([]DiffEntry, error)
```

These constants keep their names and values: `KindMissingInB` (`missing_in_b`), `KindMissingInA` (`missing_in_a`), `KindTypeMismatch` (`type_mismatch`), `KindValueMismatch` (`value_mismatch`), `KindArrayMismatch` (`array_mismatch`).

## Constraints / Non-goals
- Do not change `main.go` or `static/`. Spec 03 removes the web app; until then it only needs to compile.
- `CompareJSON` returns results in document order. Grouping by kind belongs to the TUI.
- No ignore rules and no order-insensitive array matching.
- Standard library only.

## Architecture decisions
- Values are `json.RawMessage`, not `any`, so that the exact number spelling survives, absent is distinct from `null`, and the web app still compiles.
- `array_mismatch` stays for differing elements at a shared index. Only extra elements changed, because that was the ambiguous case.
- Do not compare numbers by expanding them with `big.Rat` or `big.Float`: a huge exponent can use excessive memory or lose precision.

## References
- **Example to copy**: the current recursive structure of `compare/compare.go`.
- **Conventions**: extend the table in `compare/compare_test.go`. Update tests only where this spec changes the behaviour or the value type.
- Business rules: `docs/comparison.md`.

## Verification
- **Setup**: none.
- **Run**: `go build ./... && go vet ./... && go test ./...`
- **Done when**: all commands pass, and tests in `compare/` cover every numbered requirement. The order test uses objects with many keys and repeats the comparison, so that random map order would make it fail.
- **Manual check**: none.
