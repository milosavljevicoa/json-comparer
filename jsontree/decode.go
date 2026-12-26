package jsontree

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	unicodeEscapeDigits = 4
	unicodeEscapeLength = len(`\u`) + unicodeEscapeDigits
)

var simpleEscapes = map[byte]byte{
	'"': '"', '\\': '\\', '/': '/',
	'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t',
}

// DecodeString returns the value of a valid JSON string literal, such as the
// Literal of a String node. Different lone surrogates give different values.
func DecodeString(literal string) string {
	rest := literal[1 : len(literal)-1]
	if !strings.Contains(rest, `\`) {
		return rest
	}
	decoded := make([]byte, 0, len(rest))
	for rest != "" {
		if rest[0] != '\\' {
			decoded = append(decoded, rest[0])
			rest = rest[1:]
			continue
		}
		if rest[1] != 'u' {
			decoded = append(decoded, simpleEscapes[rest[1]])
			rest = rest[2:]
			continue
		}
		r, length := decodeUnicodeEscape(rest)
		decoded = appendRune(decoded, r)
		rest = rest[length:]
	}
	return string(decoded)
}

// decodeUnicodeEscape decodes the \uXXXX escape or surrogate pair at the start
// of s, and returns its length in bytes.
func decodeUnicodeEscape(s string) (r rune, length int) {
	first := hexValue(s)
	next := s[unicodeEscapeLength:]
	if utf16.IsSurrogate(first) && strings.HasPrefix(next, `\u`) {
		if pair := utf16.DecodeRune(first, hexValue(next)); pair != utf8.RuneError {
			return pair, 2 * unicodeEscapeLength
		}
	}
	return first, unicodeEscapeLength
}

func hexValue(escape string) rune {
	digits := escape[len(`\u`):unicodeEscapeLength]
	value, err := strconv.ParseUint(digits, 16, 16)
	if err != nil {
		panic(fmt.Sprintf("jsontree: unvalidated unicode escape %q", escape[:unicodeEscapeLength]))
	}
	return rune(value)
}

// appendRune appends r as UTF-8. Lone surrogates have no UTF-8 form, and Go
// would turn them all into U+FFFD, which would make different keys look like
// duplicates. They get the three bytes that the UTF-8 scheme would give them.
func appendRune(b []byte, r rune) []byte {
	if !utf16.IsSurrogate(r) {
		return utf8.AppendRune(b, r)
	}
	return append(b, 0xE0|byte(r>>12), 0x80|byte(r>>6)&0x3F, 0x80|byte(r)&0x3F)
}
