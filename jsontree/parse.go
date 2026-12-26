package jsontree

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// maxDepth is the same nesting limit that encoding/json uses.
const maxDepth = 10_000

// ParseError describes why and where a text is not valid JSON.
type ParseError struct {
	Line, Column int // 1-based; Column counts characters, not bytes
	Msg          string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Column, e.Msg)
}

// Parse reads exactly one JSON value. The error is always a *ParseError.
func Parse(text string) (*Node, error) {
	p := &parser{text: text}
	p.skipSpace()
	root, err := p.parseValue(0)
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos < len(p.text) {
		return nil, p.unexpected("end of text")
	}
	return root, nil
}

type parser struct {
	text string
	pos  int // byte offset of the next unread character
}

func (p *parser) parseValue(depth int) (*Node, error) {
	switch c := p.peek(); {
	case c == '{':
		return p.parseObject(depth)
	case c == '[':
		return p.parseArray(depth)
	case c == '"':
		return p.parseScalar(String, p.skipString)
	case c == '-' || isDigit(c):
		return p.parseScalar(Number, p.skipNumber)
	case c == 't':
		return p.parseWord(Bool, "true")
	case c == 'f':
		return p.parseWord(Bool, "false")
	case c == 'n':
		return p.parseWord(Null, "null")
	default:
		return nil, p.unexpected("a value")
	}
}

func (p *parser) parseObject(depth int) (*Node, error) {
	seenKeys := map[string]bool{}
	return p.parseContainer(Object, depth, func() (*Node, error) {
		return p.parseMember(depth+1, seenKeys)
	})
}

func (p *parser) parseArray(depth int) (*Node, error) {
	return p.parseContainer(Array, depth, func() (*Node, error) {
		return p.parseValue(depth + 1)
	})
}

func (p *parser) parseContainer(kind Kind, depth int, parseChild func() (*Node, error)) (*Node, error) {
	if depth >= maxDepth {
		return nil, p.errorAt(p.pos, fmt.Sprintf("nesting is deeper than %d levels", maxDepth))
	}
	node := &Node{Kind: kind, Children: []*Node{}}
	_, closing := node.brackets()

	p.pos++
	p.skipSpace()
	if p.peek() == closing[0] {
		p.pos++
		return node, nil
	}
	for {
		child, err := parseChild()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, child)

		p.skipSpace()
		switch p.peek() {
		case ',':
			p.pos++
			p.skipSpace()
		case closing[0]:
			p.pos++
			return node, nil
		default:
			return nil, p.unexpected(fmt.Sprintf("',' or '%s'", closing))
		}
	}
}

func (p *parser) parseMember(depth int, seenKeys map[string]bool) (*Node, error) {
	if p.peek() != '"' {
		return nil, p.unexpected("a quoted key")
	}
	keyStart := p.pos
	if err := p.skipString(); err != nil {
		return nil, err
	}
	keyLiteral := p.text[keyStart:p.pos]
	key := DecodeString(keyLiteral)
	if seenKeys[key] {
		return nil, p.errorAt(keyStart, fmt.Sprintf("duplicate key %q", key))
	}
	seenKeys[key] = true

	p.skipSpace()
	if p.peek() != ':' {
		return nil, p.unexpected("':'")
	}
	p.pos++
	p.skipSpace()

	node, err := p.parseValue(depth)
	if err != nil {
		return nil, err
	}
	node.Key = key
	node.KeyLiteral = keyLiteral
	return node, nil
}

func (p *parser) parseScalar(kind Kind, skip func() error) (*Node, error) {
	start := p.pos
	if err := skip(); err != nil {
		return nil, err
	}
	return &Node{Kind: kind, Literal: p.text[start:p.pos]}, nil
}

func (p *parser) parseWord(kind Kind, word string) (*Node, error) {
	return p.parseScalar(kind, func() error {
		for i := range len(word) {
			if p.peek() != word[i] {
				return p.unexpected(word)
			}
			p.pos++
		}
		return nil
	})
}

func (p *parser) skipNumber() error {
	if p.peek() == '-' {
		p.pos++
	}
	if p.peek() == '0' {
		p.pos++
	} else if err := p.skipDigits(); err != nil {
		return err
	}
	if p.peek() == '.' {
		p.pos++
		if err := p.skipDigits(); err != nil {
			return err
		}
	}
	if p.peek() == 'e' || p.peek() == 'E' {
		p.pos++
		if p.peek() == '+' || p.peek() == '-' {
			p.pos++
		}
		return p.skipDigits()
	}
	return nil
}

func (p *parser) skipDigits() error {
	if !isDigit(p.peek()) {
		return p.unexpected("a digit")
	}
	for isDigit(p.peek()) {
		p.pos++
	}
	return nil
}

func (p *parser) skipString() error {
	p.pos++
	for p.pos < len(p.text) {
		switch c := p.text[p.pos]; {
		case c == '"':
			p.pos++
			return nil
		case c == '\\':
			if err := p.skipEscape(); err != nil {
				return err
			}
		case c < ' ':
			return p.errorAt(p.pos, fmt.Sprintf("control character %q must be escaped in a string", c))
		default:
			p.pos++
		}
	}
	return p.unexpected("a closing '\"'")
}

func (p *parser) skipEscape() error {
	p.pos++
	switch p.peek() {
	case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		p.pos++
		return nil
	case 'u':
		p.pos++
		for range unicodeEscapeDigits {
			if !isHexDigit(p.peek()) {
				return p.unexpected("a hexadecimal digit")
			}
			p.pos++
		}
		return nil
	default:
		return p.unexpected("a valid escape character")
	}
}

func (p *parser) skipSpace() {
	for {
		switch p.peek() {
		case ' ', '\t', '\r', '\n':
			p.pos++
		default:
			return
		}
	}
}

// peek returns the next byte, or 0 at the end of the text. A literal 0 byte is
// never valid JSON outside strings, so callers need not tell the two apart.
func (p *parser) peek() byte {
	if p.pos >= len(p.text) {
		return 0
	}
	return p.text[p.pos]
}

func (p *parser) unexpected(expected string) *ParseError {
	if p.pos >= len(p.text) {
		return p.errorAt(p.pos, "unexpected end of text, expected "+expected)
	}
	c, _ := utf8.DecodeRuneInString(p.text[p.pos:])
	return p.errorAt(p.pos, fmt.Sprintf("unexpected character %q, expected %s", c, expected))
}

func (p *parser) errorAt(offset int, msg string) *ParseError {
	before := p.text[:offset]
	lineStart := strings.LastIndexByte(before, '\n') + 1
	return &ParseError{
		Line:   strings.Count(before, "\n") + 1,
		Column: utf8.RuneCountInString(before[lineStart:]) + 1,
		Msg:    msg,
	}
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

func isHexDigit(c byte) bool {
	return isDigit(c) || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}
