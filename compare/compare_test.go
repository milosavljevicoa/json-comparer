package compare_test

import (
	"testing"

	"json-comparer/compare"
)

func TestCompareJSON(t *testing.T) {
	tests := []struct {
		name      string
		a         string
		b         string
		wantCount int
		wantDiffs []compare.DiffEntry
	}{
		{
			name:      "identical_objects",
			a:         `{"x":1,"y":"hello"}`,
			b:         `{"x":1,"y":"hello"}`,
			wantCount: 0,
		},
		{
			name: "key_only_in_a",
			a:    `{"x":1,"only_a":true}`,
			b:    `{"x":1}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "only_a", Kind: "missing_in_b", ValueA: true, ValueB: nil},
			},
		},
		{
			name: "key_only_in_b",
			a:    `{"x":1}`,
			b:    `{"x":1,"only_b":"hello"}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "only_b", Kind: "missing_in_a", ValueA: nil, ValueB: "hello"},
			},
		},
		{
			name: "different_string_values",
			a:    `{"name":"alice"}`,
			b:    `{"name":"bob"}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "name", Kind: "value_mismatch", ValueA: "alice", ValueB: "bob"},
			},
		},
		{
			name: "string_vs_number",
			a:    `{"val":"42"}`,
			b:    `{"val":42}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "val", Kind: "type_mismatch", ValueA: "42", ValueB: float64(42)},
			},
		},
		{
			name: "nested_objects",
			a:    `{"parent":{"child":"old"}}`,
			b:    `{"parent":{"child":"new"}}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "parent.child", Kind: "value_mismatch", ValueA: "old", ValueB: "new"},
			},
		},
		{
			name:      "identical_arrays",
			a:         `[1,2,3]`,
			b:         `[1,2,3]`,
			wantCount: 0,
		},
		{
			name: "array_diff_at_index",
			a:    `[10,20,30]`,
			b:    `[10,99,30]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[1]", Kind: "array_mismatch", ValueA: float64(20), ValueB: float64(99)},
			},
		},
		{
			name: "array_different_lengths",
			a:    `[1,2]`,
			b:    `[1,2,3]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[2]", Kind: "array_mismatch", ValueA: nil, ValueB: float64(3)},
			},
		},
		{
			name: "mixed_nesting",
			a:    `{"items":[{"val":1},{"val":2}]}`,
			b:    `{"items":[{"val":1},{"val":99}]}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "items[1].val", Kind: "value_mismatch", ValueA: float64(2), ValueB: float64(99)},
			},
		},
		{
			name: "null_vs_string_null",
			a:    `{"x":null}`,
			b:    `{"x":"null"}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "x", Kind: "type_mismatch", ValueA: nil, ValueB: "null"},
			},
		},
		{
			name: "null_value_absent_in_b",
			a:    `{"x":null}`,
			b:    `{}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "x", Kind: "missing_in_b", ValueA: nil, ValueB: nil},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			diffs, err := compare.CompareJSON(tc.a, tc.b)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tc.wantDiffs != nil {
				if len(diffs) != len(tc.wantDiffs) {
					t.Fatalf("got %d diffs, want %d: %+v", len(diffs), len(tc.wantDiffs), diffs)
				}
				// Build a map of expected diffs keyed by path for order-insensitive matching.
				expected := make(map[string]compare.DiffEntry, len(tc.wantDiffs))
				for _, e := range tc.wantDiffs {
					expected[e.Path] = e
				}
				for _, got := range diffs {
					want, ok := expected[got.Path]
					if !ok {
						t.Errorf("unexpected diff at path %q: %+v", got.Path, got)
						continue
					}
					if got.Kind != want.Kind {
						t.Errorf("path %q: got kind %q, want %q", got.Path, got.Kind, want.Kind)
					}
					if got.ValueA != want.ValueA {
						t.Errorf("path %q: got ValueA %v (%T), want %v (%T)", got.Path, got.ValueA, got.ValueA, want.ValueA, want.ValueA)
					}
					if got.ValueB != want.ValueB {
						t.Errorf("path %q: got ValueB %v (%T), want %v (%T)", got.Path, got.ValueB, got.ValueB, want.ValueB, want.ValueB)
					}
				}
			} else {
				// wantCount scenario (zero diffs expected).
				if len(diffs) != tc.wantCount {
					t.Fatalf("got %d diffs, want %d: %+v", len(diffs), tc.wantCount, diffs)
				}
			}
		})
	}
}

func TestCompareJSON_ReturnEmptySliceNotNil(t *testing.T) {
	diffs, err := compare.CompareJSON(`{"a":1}`, `{"a":1}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diffs == nil {
		t.Fatal("expected non-nil slice for identical JSON, got nil")
	}
	if len(diffs) != 0 {
		t.Fatalf("expected 0 diffs, got %d", len(diffs))
	}
}

func TestCompareJSON_InvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
	}{
		{"invalid_a", `{bad json}`, `{"x":1}`},
		{"invalid_b", `{"x":1}`, `{bad json}`},
		{"both_invalid", `bad`, `also bad`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compare.CompareJSON(tc.a, tc.b)
			if err == nil {
				t.Fatal("expected error for invalid JSON, got nil")
			}
		})
	}
}
