package compare_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/milosavljevicoa/json-vizavi/compare"
	"github.com/milosavljevicoa/json-vizavi/jsontree"
)

func raw(text string) json.RawMessage {
	return json.RawMessage(text)
}

func TestCompareJSON(t *testing.T) {
	tests := []struct {
		name      string
		a         string
		b         string
		wantDiffs []compare.DiffEntry
	}{
		{
			name:      "identical_objects",
			a:         `{"x":1,"y":"hello"}`,
			b:         `{"x":1,"y":"hello"}`,
			wantDiffs: []compare.DiffEntry{},
		},
		{
			name: "key_only_in_a",
			a:    `{"x":1,"only_a":true}`,
			b:    `{"x":1}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "only_a", Kind: "missing_in_b", ValueA: raw(`true`), ValueB: nil},
			},
		},
		{
			name: "key_only_in_b",
			a:    `{"x":1}`,
			b:    `{"x":1,"only_b":"hello"}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "only_b", Kind: "missing_in_a", ValueA: nil, ValueB: raw(`"hello"`)},
			},
		},
		{
			name: "different_string_values",
			a:    `{"name":"alice"}`,
			b:    `{"name":"bob"}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "name", Kind: "value_mismatch", ValueA: raw(`"alice"`), ValueB: raw(`"bob"`)},
			},
		},
		{
			name: "string_vs_number",
			a:    `{"val":"42"}`,
			b:    `{"val":42}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "val", Kind: "type_mismatch", ValueA: raw(`"42"`), ValueB: raw(`42`)},
			},
		},
		{
			name: "nested_objects",
			a:    `{"parent":{"child":"old"}}`,
			b:    `{"parent":{"child":"new"}}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "parent.child", Kind: "value_mismatch", ValueA: raw(`"old"`), ValueB: raw(`"new"`)},
			},
		},
		{
			name:      "identical_arrays",
			a:         `[1,2,3]`,
			b:         `[1,2,3]`,
			wantDiffs: []compare.DiffEntry{},
		},
		{
			name: "array_diff_at_index",
			a:    `[10,20,30]`,
			b:    `[10,99,30]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[1]", Kind: "array_mismatch", ValueA: raw(`20`), ValueB: raw(`99`)},
			},
		},
		{
			name: "array_different_lengths",
			a:    `[1,2]`,
			b:    `[1,2,3]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[2]", Kind: "missing_in_a", ValueA: nil, ValueB: raw(`3`)},
			},
		},
		{
			name: "mixed_nesting",
			a:    `{"items":[{"val":1},{"val":2}]}`,
			b:    `{"items":[{"val":1},{"val":99}]}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "items[1].val", Kind: "value_mismatch", ValueA: raw(`2`), ValueB: raw(`99`)},
			},
		},
		{
			name: "null_vs_string_null",
			a:    `{"x":null}`,
			b:    `{"x":"null"}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "x", Kind: "type_mismatch", ValueA: raw(`null`), ValueB: raw(`"null"`)},
			},
		},
		{
			name: "null_value_absent_in_b",
			a:    `{"x":null}`,
			b:    `{}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "x", Kind: "missing_in_b", ValueA: raw(`null`), ValueB: nil},
			},
		},
		{
			name: "array_element_only_in_a",
			a:    `[1,{"k":[ 2 ]}]`,
			b:    `[1]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[1]", Kind: "missing_in_b", ValueA: raw(`{"k":[2]}`), ValueB: nil},
			},
		},
		{
			name: "extra_null_element_is_not_absent",
			a:    `[1]`,
			b:    `[1,null]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[1]", Kind: "missing_in_a", ValueA: nil, ValueB: raw(`null`)},
			},
		},
		{
			name: "array_elements_of_different_types",
			a:    `[1,null,{},[]]`,
			b:    `["1",0,[],"x"]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[0]", Kind: "array_mismatch", ValueA: raw(`1`), ValueB: raw(`"1"`)},
				{Path: "[1]", Kind: "array_mismatch", ValueA: raw(`null`), ValueB: raw(`0`)},
				{Path: "[2]", Kind: "array_mismatch", ValueA: raw(`{}`), ValueB: raw(`[]`)},
				{Path: "[3]", Kind: "array_mismatch", ValueA: raw(`[]`), ValueB: raw(`"x"`)},
			},
		},
		{
			name: "member_of_array_element_uses_member_kinds",
			a:    `[{"t":1,"v":true}]`,
			b:    `[{"t":null,"v":false}]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[0].t", Kind: "type_mismatch", ValueA: raw(`1`), ValueB: raw(`null`)},
				{Path: "[0].v", Kind: "value_mismatch", ValueA: raw(`true`), ValueB: raw(`false`)},
			},
		},
		{
			name: "object_vs_array_member",
			a:    `{"x":{}}`,
			b:    `{"x":[]}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "x", Kind: "type_mismatch", ValueA: raw(`{}`), ValueB: raw(`[]`)},
			},
		},
		{
			name: "root_type_mismatch",
			a:    `null`,
			b:    `{"x": 1}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "", Kind: "type_mismatch", ValueA: raw(`null`), ValueB: raw(`{"x":1}`)},
			},
		},
		{
			name: "root_value_mismatch",
			a:    `1`,
			b:    `2`,
			wantDiffs: []compare.DiffEntry{
				{Path: "", Kind: "value_mismatch", ValueA: raw(`1`), ValueB: raw(`2`)},
			},
		},
		{
			name: "nested_paths",
			a:    `{"user":{"address":{"city":"A"}},"items":[0,0,[1]]}`,
			b:    `{"user":{"address":{"city":"B"}},"items":[0,0,[2]]}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "user.address.city", Kind: "value_mismatch", ValueA: raw(`"A"`), ValueB: raw(`"B"`)},
				{Path: "items[2][0]", Kind: "array_mismatch", ValueA: raw(`1`), ValueB: raw(`2`)},
			},
		},
		{
			name:      "object_key_order_is_ignored",
			a:         `{"x":1,"y":{"p":1,"q":2}}`,
			b:         `{"y":{"q":2,"p":1},"x":1}`,
			wantDiffs: []compare.DiffEntry{},
		},
		{
			name:      "escaped_key_matches",
			a:         `{"A":1}`,
			b:         `{"\u0041":1}`,
			wantDiffs: []compare.DiffEntry{},
		},
		{
			name: "array_order_matters",
			a:    `[1,2]`,
			b:    `[2,1]`,
			wantDiffs: []compare.DiffEntry{
				{Path: "[0]", Kind: "array_mismatch", ValueA: raw(`1`), ValueB: raw(`2`)},
				{Path: "[1]", Kind: "array_mismatch", ValueA: raw(`2`), ValueB: raw(`1`)},
			},
		},
		{
			name: "values_keep_their_source_spelling",
			a:    `{"n":1.50e+3,"s":"\u0041"}`,
			b:    `{"n":7,"s":"B"}`,
			wantDiffs: []compare.DiffEntry{
				{Path: "n", Kind: "value_mismatch", ValueA: raw(`1.50e+3`), ValueB: raw(`7`)},
				{Path: "s", Kind: "value_mismatch", ValueA: raw(`"\u0041"`), ValueB: raw(`"B"`)},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			diffs, err := compare.CompareJSON(tc.a, tc.b)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(diffs, tc.wantDiffs) {
				t.Errorf("got %s\nwant %s", describe(diffs), describe(tc.wantDiffs))
			}
		})
	}
}

func describe(diffs []compare.DiffEntry) string {
	var b strings.Builder
	for _, d := range diffs {
		fmt.Fprintf(&b, "\n  %q %s A=%q B=%q", d.Path, d.Kind, d.ValueA, d.ValueB)
	}
	return b.String()
}

func TestCompareJSON_ScalarEquality(t *testing.T) {
	const longExponent = "100000000000000000000000000000"
	const longExponentMinusOne = "99999999999999999999999999999"
	tests := []struct {
		a, b  string
		equal bool
	}{
		{`1`, `1.0`, true},
		{`1`, `10e-1`, true},
		{`1`, `0.001E+3`, true},
		{`100`, `1e2`, true},
		{`-1.50`, `-15e-1`, true},
		{`0`, `-0`, true},
		{`0`, `-0.00e999999999`, true},
		{`1`, `-1`, false},
		{`1`, `10`, false},
		{`0`, `1e-999999999`, false},
		{`9007199254740993`, `9007199254740992`, false},
		{`9007199254740993`, `9007199254740993.000`, true},
		{`0.1234567890123456789012345678901`, `0.1234567890123456789012345678902`, false},
		{`1e999999999`, `10e999999998`, true},
		{`1e999999999`, `1e999999998`, false},
		{`1e999999999`, `1e-999999999`, false},
		{`1e2305843009213693951`, `0.1e2305843009213693952`, true},
		{`1e-2305843009213693952`, `10e-2305843009213693953`, true},
		{`1e` + longExponent, `10e` + longExponentMinusOne, true},
		{`1e+000` + longExponent, `10e` + longExponentMinusOne, true},
		{`1e-` + longExponent, `0.1e-` + longExponentMinusOne, true},
		{`1e` + longExponent, `1e` + longExponentMinusOne, false},
		{`1e` + longExponent, `1e-` + longExponent, false},

		{`"A"`, `"\u0041"`, true},
		{`"/"`, `"\/"`, true},
		{`"😀"`, `"\ud83d\ude00"`, true},
		{`"A"`, `"a"`, false},
		{`"\ud800"`, `"\ud801"`, false},

		{`true`, `true`, true},
		{`true`, `false`, false},
		{`null`, `null`, true},
	}
	for _, tc := range tests {
		for _, pair := range [][2]string{{tc.a, tc.b}, {tc.b, tc.a}} {
			t.Run(pair[0]+" vs "+pair[1], func(t *testing.T) {
				diffs, err := compare.CompareJSON(pair[0], pair[1])
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if equal := len(diffs) == 0; equal != tc.equal {
					t.Errorf("got equal %t, want %t", equal, tc.equal)
				}
			})
		}
	}
}

func TestCompareJSON_HugeInputsAreFast(t *testing.T) {
	const (
		size  = 5_000_000
		depth = 9_000
		limit = 3 * time.Second
	)
	digits := strings.Repeat("7", size)
	longKey := strings.Repeat("k", size/depth)
	nested := strings.Repeat(`{"`+longKey+`":`, depth) + "%d" + strings.Repeat("}", depth)

	tests := []struct {
		name, a, b string
	}{
		{"huge_exponent", `1e999999999`, `2e999999999`},
		{"long_exponent", `1e` + digits, `1e` + digits + `7`},
		{"long_mantissa", digits, digits + `7`},
		{"deep_nesting_with_long_keys", fmt.Sprintf(nested, 1), fmt.Sprintf(nested, 2)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Now()
			diffs, err := compare.CompareJSON(tc.a, tc.b)
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(diffs) != 1 {
				t.Errorf("got %d differences, want 1", len(diffs))
			}
			if elapsed > limit {
				t.Errorf("took %v, want at most %v", elapsed, limit)
			}
		})
	}
}

func TestCompareJSON_OrderIsFixed(t *testing.T) {
	const (
		keys        = 50
		repetitions = 20
	)
	var membersA, membersB, wantPaths []string
	for i := keys; i > 0; i-- {
		membersA = append(membersA, fmt.Sprintf(`"a%d":1,"both%d":{"x":1,"y":[1,2]}`, i, i))
		wantPaths = append(wantPaths,
			fmt.Sprintf("a%d", i),
			fmt.Sprintf("both%d.x", i),
			fmt.Sprintf("both%d.y[0]", i),
			fmt.Sprintf("both%d.y[1]", i),
			fmt.Sprintf("both%d.z", i))
	}
	for i := 1; i <= keys; i++ {
		membersB = append(membersB, fmt.Sprintf(`"b%d":1,"both%d":{"z":1,"y":[3],"x":2}`, i, i))
		wantPaths = append(wantPaths, fmt.Sprintf("b%d", i))
	}
	a := "{" + strings.Join(membersA, ",") + "}"
	b := "{" + strings.Join(membersB, ",") + "}"

	for range repetitions {
		diffs, err := compare.CompareJSON(a, b)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var gotPaths []string
		for _, d := range diffs {
			gotPaths = append(gotPaths, d.Path)
		}
		if !reflect.DeepEqual(gotPaths, wantPaths) {
			t.Fatalf("got paths  %q\nwant paths %q", gotPaths, wantPaths)
		}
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
		name       string
		a          string
		b          string
		wantPrefix string
		wantLine   int
	}{
		{"invalid_a", `{bad json}`, `{"x":1}`, "parsing JSON A: ", 1},
		{"invalid_b", `{"x":1}`, "{\nbad json}", "parsing JSON B: ", 2},
		{"both_invalid", `bad`, "\nalso bad", "parsing JSON A: ", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compare.CompareJSON(tc.a, tc.b)
			if err == nil {
				t.Fatal("expected error for invalid JSON, got nil")
			}
			if !strings.HasPrefix(err.Error(), tc.wantPrefix) {
				t.Errorf("got error %q, want prefix %q", err, tc.wantPrefix)
			}
			var parseErr *jsontree.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("got error %T, want it to wrap *jsontree.ParseError", err)
			}
			if parseErr.Line != tc.wantLine {
				t.Errorf("got line %d, want %d", parseErr.Line, tc.wantLine)
			}
		})
	}
}
