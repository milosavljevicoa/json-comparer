package jsontree_test

import (
	"reflect"
	"testing"

	"github.com/milosavljevicoa/json-vizavi/jsontree"
)

const messyDocument = ` {"b" :1.0, "\u0061":[ ],"list":[1e3,{"x y":"a, b: c"} , [null]],"o":{ }}`

func TestFormat(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"scalar", ` 1.0 `, `1.0`},
		{"empty_object", `{ }`, `{}`},
		{"empty_array", `[ ]`, `[]`},
		{"nested", messyDocument, `{
  "b": 1.0,
  "\u0061": [],
  "list": [
    1e3,
    {
      "x y": "a, b: c"
    },
    [
      null
    ]
  ],
  "o": {}
}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := jsontree.Format(mustParse(t, tt.text)); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestCompact(t *testing.T) {
	want := `{"b":1.0,"\u0061":[],"list":[1e3,{"x y":"a, b: c"},[null]],"o":{}}`
	if got := jsontree.Compact(mustParse(t, messyDocument)); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestOutputParsesToEqualTree(t *testing.T) {
	root := mustParse(t, messyDocument)
	for name, output := range map[string]string{
		"Format":  jsontree.Format(root),
		"Compact": jsontree.Compact(root),
	} {
		if !reflect.DeepEqual(mustParse(t, output), root) {
			t.Errorf("%s output parses to a different tree: %s", name, output)
		}
	}
}

func TestSortKeys(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"every_depth", `{"b":{"d":1,"c":2},"a":[{"z":1,"y":[{"n":1,"m":2}]}]}`, `{"a":[{"y":[{"m":2,"n":1}],"z":1}],"b":{"c":2,"d":1}}`},
		{"array_order_kept", `[3,1,{"b":1,"a":1},2]`, `[3,1,{"a":1,"b":1},2]`},
		{"go_string_order", `{"é":1,"a":2,"Z":3,"":4,"10":5,"9":6}`, `{"":4,"10":5,"9":6,"Z":3,"a":2,"é":1}`},
		{"decoded_keys", `{"b":1,"\u0063":2,"\u0061":3}`, `{"\u0061":3,"b":1,"\u0063":2}`},
		{"scalar", `1`, `1`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := mustParse(t, tt.text)
			jsontree.SortKeys(root)
			if got := jsontree.Compact(root); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
