package jsontree_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/milosavljevicoa/json-vizavi/jsontree"
)

func mustParse(t *testing.T, text string) *jsontree.Node {
	t.Helper()
	root, err := jsontree.Parse(text)
	if err != nil {
		t.Fatalf("Parse(%.80q): %v", text, err)
	}
	return root
}

func nested(depth int) string {
	return strings.Repeat("[", depth) + strings.Repeat("]", depth)
}

func TestParseScalarsKeepSpelling(t *testing.T) {
	tests := []struct {
		text string
		kind jsontree.Kind
	}{
		{`1.0`, jsontree.Number},
		{`1e3`, jsontree.Number},
		{`-0`, jsontree.Number},
		{`0.5E-10`, jsontree.Number},
		{`2e+7`, jsontree.Number},
		{`9007199254740993`, jsontree.Number},
		{`"\u0041"`, jsontree.String},
		{`"\"\\\/\b\f\n\r\t"`, jsontree.String},
		{`"héllo 😀"`, jsontree.String},
		{`""`, jsontree.String},
		{`true`, jsontree.Bool},
		{`false`, jsontree.Bool},
		{`null`, jsontree.Null},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got := mustParse(t, " \t\r\n"+tt.text+"\n ")
			want := &jsontree.Node{Kind: tt.kind, Literal: tt.text}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestParseKeepsOrderAndKeySpelling(t *testing.T) {
	got := mustParse(t, `{ "z" : 1, "\u0061" : [ true, {} ], "m" : [] }`)
	want := &jsontree.Node{Kind: jsontree.Object, Children: []*jsontree.Node{
		{Kind: jsontree.Number, Key: "z", KeyLiteral: `"z"`, Literal: "1"},
		{Kind: jsontree.Array, Key: "a", KeyLiteral: `"\u0061"`, Children: []*jsontree.Node{
			{Kind: jsontree.Bool, Literal: "true"},
			{Kind: jsontree.Object, Children: []*jsontree.Node{}},
		}},
		{Kind: jsontree.Array, Key: "m", KeyLiteral: `"m"`, Children: []*jsontree.Node{}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s, want %s", jsontree.Compact(got), jsontree.Compact(want))
	}
}

func TestParseDecodesKeys(t *testing.T) {
	tests := []struct{ literal, want string }{
		{`""`, ""},
		{`"\"\\\/\b\f\n\r\t"`, "\"\\/\b\f\n\r\t"},
		{`"x\u00e9y"`, "xéy"},
		{`"\ud83d\uDE00!"`, "😀!"},
		{`"\ud800"`, "\xed\xa0\x80"},
		{`"\ud800\u0041"`, "\xed\xa0\x80A"},
		{`"\ud800\ud83d\ude00"`, "\xed\xa0\x80😀"},
	}
	for _, tt := range tests {
		t.Run(tt.literal, func(t *testing.T) {
			root := mustParse(t, `{`+tt.literal+`:1}`)
			if got := root.Children[0].Key; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, text   string
		line, column int
		msgContains  string
	}{
		{"empty", "", 1, 1, "unexpected end"},
		{"only_whitespace", " \n ", 2, 2, "unexpected end"},
		{"trailing_value", "1 2", 1, 3, "end of text"},
		{"trailing_bracket", "{}\n}", 2, 1, "end of text"},
		{"not_json", "hello", 1, 1, "a value"},
		{"bad_word", "[trux]", 1, 5, "true"},
		{"long_word", "nulls", 1, 5, "end of text"},
		{"unclosed_object", `{"a":1`, 1, 7, "',' or '}'"},
		{"unclosed_array", "[1", 1, 3, "',' or ']'"},
		{"wrong_bracket", "[1}", 1, 3, "',' or ']'"},
		{"trailing_comma_array", "[1,]", 1, 4, "a value"},
		{"trailing_comma_object", "{\n  \"a\": 1,\n}", 3, 1, "a quoted key"},
		{"unquoted_key", "{a:1}", 1, 2, "a quoted key"},
		{"missing_colon", `{"a" 1}`, 1, 6, "':'"},
		{"leading_zero", "01", 1, 2, "end of text"},
		{"lone_minus", "-", 1, 2, "a digit"},
		{"plus_sign", "+1", 1, 1, "a value"},
		{"no_fraction_digits", "1.", 1, 3, "a digit"},
		{"no_exponent_digits", "1e+", 1, 4, "a digit"},
		{"unterminated_string", `"abc`, 1, 5, "closing"},
		{"unterminated_escape", `"\`, 1, 3, "escape"},
		{"bad_escape", `"\x"`, 1, 3, "escape"},
		{"bad_unicode_escape", `"\u00g0"`, 1, 6, "hexadecimal"},
		{"raw_newline_in_string", "\"a\nb\"", 1, 3, "control character"},
		{"column_counts_characters", `["é😀", x]`, 1, 8, "a value"},
		{"after_crlf", "[\r\n  x]", 2, 3, "a value"},
		{"duplicate_key", "{\"a\": 1,\n \"a\": 2}", 2, 2, "duplicate key"},
		{"duplicate_escaped_key", `{"a":1,"\u0061":2}`, 1, 8, "duplicate key"},
		{"duplicate_nested_key", `[{"b":{"a":1,"a":2}}]`, 1, 14, "duplicate key"},
		{"too_deep", nested(10_001), 1, 10_001, "deeper"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := jsontree.Parse(tt.text)
			var parseErr *jsontree.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("got error %v, want a *ParseError", err)
			}
			if root != nil {
				t.Error("got a node together with an error")
			}
			if parseErr.Line != tt.line || parseErr.Column != tt.column {
				t.Errorf("got position %d:%d, want %d:%d", parseErr.Line, parseErr.Column, tt.line, tt.column)
			}
			if !strings.Contains(parseErr.Msg, tt.msgContains) {
				t.Errorf("message %q does not contain %q", parseErr.Msg, tt.msgContains)
			}
		})
	}
}

func TestParseErrorTextIncludesPosition(t *testing.T) {
	err := &jsontree.ParseError{Line: 3, Column: 14, Msg: "broken"}
	if got, want := err.Error(), "line 3, column 14: broken"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestParseAllowsSameKeyInDifferentObjects(t *testing.T) {
	mustParse(t, `{"a":{"a":1},"b":[{"a":1},{"a":2}]}`)
}

func TestParseKeepsDifferentLoneSurrogateKeysApart(t *testing.T) {
	mustParse(t, `{"\ud800":1,"\ud801":2}`)
}

func TestParseAcceptsMaximumNesting(t *testing.T) {
	text := nested(10_000)
	if got := jsontree.Compact(mustParse(t, text)); got != text {
		t.Error("deeply nested document changed")
	}
}

func FuzzParseMatchesEncodingJSON(f *testing.F) {
	for _, seed := range []string{`{"a":[1,"\u0041",null]}`, `[1.5e3,`, "", `"\ud83d\ude00"`, `{"a":1,"a":2}`, "-01"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		root, err := jsontree.Parse(text)
		if err != nil {
			if json.Valid([]byte(text)) && !strings.Contains(err.Error(), "duplicate key") {
				t.Fatalf("valid JSON rejected: %v", err)
			}
			return
		}
		if !json.Valid([]byte(text)) {
			t.Fatal("invalid JSON accepted")
		}
		if !reflect.DeepEqual(mustParse(t, jsontree.Format(root)), root) {
			t.Fatal("Format changed the tree")
		}
		if !reflect.DeepEqual(mustParse(t, jsontree.Compact(root)), root) {
			t.Fatal("Compact changed the tree")
		}
	})
}
