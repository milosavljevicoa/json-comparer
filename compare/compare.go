// Package compare finds the differences between two JSON documents.
package compare

import (
	"strconv"

	"github.com/milosavljevicoa/json-vizavi/jsontree"
)

// Kind says how the two documents do not match at a path.
type Kind string

const (
	KindMissingInB    Kind = "missing_in_b"
	KindMissingInA    Kind = "missing_in_a"
	KindTypeMismatch  Kind = "type_mismatch"
	KindValueMismatch Kind = "value_mismatch"
	KindArrayMismatch Kind = "array_mismatch"
)

// Difference is one path at which the two documents do not match. It holds
// copies of the values, so later changes to the documents do not affect it.
type Difference struct {
	Path   string
	Kind   Kind
	ValueA []byte // one-line JSON text; nil when absent
	ValueB []byte
}

// Documents returns the differences between two parsed documents. Each object
// lists A's keys in A's order, then the keys found only in B. The slice is
// never nil.
func Documents(a, b *jsontree.Node) []Difference {
	c := &comparison{differences: []Difference{}}
	c.compareValues(a, b, memberMismatch)
	return c.differences
}

// mismatchKinds are the kinds to report for two values at the same path.
type mismatchKinds struct {
	differentType  Kind
	differentValue Kind
}

var (
	memberMismatch  = mismatchKinds{differentType: KindTypeMismatch, differentValue: KindValueMismatch}
	elementMismatch = mismatchKinds{differentType: KindArrayMismatch, differentValue: KindArrayMismatch}
)

type comparison struct {
	// path is a shared buffer that becomes a string only when a difference is
	// found. A string per node would be slow for deeply nested documents.
	path        []byte
	differences []Difference
}

func (c *comparison) compareValues(a, b *jsontree.Node, mismatch mismatchKinds) {
	switch {
	case a.Kind != b.Kind:
		c.report(mismatch.differentType, a, b)
	case a.Kind == jsontree.Object:
		c.compareObjects(a, b)
	case a.Kind == jsontree.Array:
		c.compareArrays(a, b)
	case !equalScalars(a, b):
		c.report(mismatch.differentValue, a, b)
	}
}

func (c *comparison) compareObjects(a, b *jsontree.Node) {
	parentLength := len(c.path)
	membersA, membersB := membersByKey(a), membersByKey(b)

	for _, memberA := range a.Children {
		c.appendKey(memberA.Key)
		if memberB, exists := membersB[memberA.Key]; exists {
			c.compareValues(memberA, memberB, memberMismatch)
		} else {
			c.report(KindMissingInB, memberA, nil)
		}
		c.path = c.path[:parentLength]
	}

	for _, memberB := range b.Children {
		if _, exists := membersA[memberB.Key]; exists {
			continue
		}
		c.appendKey(memberB.Key)
		c.report(KindMissingInA, nil, memberB)
		c.path = c.path[:parentLength]
	}
}

func (c *comparison) compareArrays(a, b *jsontree.Node) {
	parentLength := len(c.path)
	for i := range max(len(a.Children), len(b.Children)) {
		c.appendIndex(i)
		switch {
		case i >= len(a.Children):
			c.report(KindMissingInA, nil, b.Children[i])
		case i >= len(b.Children):
			c.report(KindMissingInB, a.Children[i], nil)
		default:
			c.compareValues(a.Children[i], b.Children[i], elementMismatch)
		}
		c.path = c.path[:parentLength]
	}
}

// report records a difference at the current path. An absent side is nil.
func (c *comparison) report(kind Kind, a, b *jsontree.Node) {
	c.differences = append(c.differences, Difference{
		Path:   string(c.path),
		Kind:   kind,
		ValueA: compactValue(a),
		ValueB: compactValue(b),
	})
}

func (c *comparison) appendKey(key string) {
	if len(c.path) > 0 {
		c.path = append(c.path, '.')
	}
	c.path = append(c.path, key...)
}

func (c *comparison) appendIndex(i int) {
	c.path = append(c.path, '[')
	c.path = strconv.AppendInt(c.path, int64(i), 10)
	c.path = append(c.path, ']')
}

func compactValue(n *jsontree.Node) []byte {
	if n == nil {
		return nil
	}
	return []byte(jsontree.Compact(n))
}

func membersByKey(object *jsontree.Node) map[string]*jsontree.Node {
	members := make(map[string]*jsontree.Node, len(object.Children))
	for _, member := range object.Children {
		members[member.Key] = member
	}
	return members
}

// equalScalars compares two scalars of the same kind.
func equalScalars(a, b *jsontree.Node) bool {
	if a.Literal == b.Literal {
		return true
	}
	switch a.Kind {
	case jsontree.String:
		return jsontree.DecodeString(a.Literal) == jsontree.DecodeString(b.Literal)
	case jsontree.Number:
		return parseDecimal(a.Literal) == parseDecimal(b.Literal)
	default:
		return false
	}
}
