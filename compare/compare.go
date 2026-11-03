package compare

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// DiffEntry describes a single difference found between two JSON values.
type DiffEntry struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	ValueA any    `json:"valueA"`
	ValueB any    `json:"valueB"`
}

// Kind constants for the five difference categories.
const (
	KindMissingInB   = "missing_in_b"
	KindMissingInA   = "missing_in_a"
	KindTypeMismatch = "type_mismatch"
	KindValueMismatch = "value_mismatch"
	KindArrayMismatch = "array_mismatch"
)

// CompareJSON parses two JSON strings and returns a list of differences.
// Returns an error if either string is not valid JSON.
func CompareJSON(a, b string) ([]DiffEntry, error) {
	var parsedA, parsedB any
	if err := json.Unmarshal([]byte(a), &parsedA); err != nil {
		return nil, fmt.Errorf("parsing JSON A: %w", err)
	}
	if err := json.Unmarshal([]byte(b), &parsedB); err != nil {
		return nil, fmt.Errorf("parsing JSON B: %w", err)
	}
	diffs := compare(parsedA, parsedB, "")
	if diffs == nil {
		diffs = []DiffEntry{}
	}
	return diffs, nil
}

// compare recursively walks two parsed JSON values and collects differences.
func compare(a, b any, path string) []DiffEntry {
	aMap, aIsMap := a.(map[string]any)
	bMap, bIsMap := b.(map[string]any)
	if aIsMap && bIsMap {
		return compareObjects(aMap, bMap, path)
	}

	aSlice, aIsSlice := a.([]any)
	bSlice, bIsSlice := b.([]any)
	if aIsSlice && bIsSlice {
		return compareArrays(aSlice, bSlice, path)
	}

	return compareScalars(a, b, path)
}

// compareObjects walks the union of keys from both maps and recurses.
func compareObjects(a, b map[string]any, path string) []DiffEntry {
	var diffs []DiffEntry

	for key, valA := range a {
		childPath := joinPath(path, key)
		valB, exists := b[key]
		if !exists {
			diffs = append(diffs, DiffEntry{
				Path:   childPath,
				Kind:   KindMissingInB,
				ValueA: valA,
				ValueB: nil,
			})
			continue
		}
		diffs = append(diffs, compare(valA, valB, childPath)...)
	}

	for key, valB := range b {
		if _, exists := a[key]; !exists {
			diffs = append(diffs, DiffEntry{
				Path:   joinPath(path, key),
				Kind:   KindMissingInA,
				ValueA: nil,
				ValueB: valB,
			})
		}
	}

	return diffs
}

// compareArrays walks both arrays index by index up to the longer length.
func compareArrays(a, b []any, path string) []DiffEntry {
	var diffs []DiffEntry
	length := len(a)
	if len(b) > length {
		length = len(b)
	}

	for i := 0; i < length; i++ {
		indexPath := fmt.Sprintf("%s[%d]", path, i)
		if i >= len(a) {
			diffs = append(diffs, DiffEntry{
				Path:   indexPath,
				Kind:   KindArrayMismatch,
				ValueA: nil,
				ValueB: b[i],
			})
			continue
		}
		if i >= len(b) {
			diffs = append(diffs, DiffEntry{
				Path:   indexPath,
				Kind:   KindArrayMismatch,
				ValueA: a[i],
				ValueB: nil,
			})
			continue
		}
		// Both indices exist; compare them.
		// For arrays of objects or nested structures, recurse.
		// For scalar differences at the array level, emit array_mismatch.
		inner := compare(a[i], b[i], indexPath)
		// If compare produced entries at the indexPath level (scalar diff),
		// they'll have a deeper path. But if the elements themselves differ
		// as scalars we need to re-check and emit array_mismatch instead.
		if len(inner) == 1 && (inner[0].Kind == KindTypeMismatch || inner[0].Kind == KindValueMismatch) && inner[0].Path == indexPath {
			diffs = append(diffs, DiffEntry{
				Path:   indexPath,
				Kind:   KindArrayMismatch,
				ValueA: a[i],
				ValueB: b[i],
			})
		} else {
			diffs = append(diffs, inner...)
		}
	}

	return diffs
}

// compareScalars compares two non-object, non-array values.
func compareScalars(a, b any, path string) []DiffEntry {
	// Nil (JSON null) has no Go type; check it explicitly before reflect.
	aIsNil := a == nil
	bIsNil := b == nil

	if aIsNil != bIsNil {
		return []DiffEntry{{Path: path, Kind: KindTypeMismatch, ValueA: a, ValueB: b}}
	}
	if aIsNil && bIsNil {
		return nil
	}

	aType := reflect.TypeOf(a)
	bType := reflect.TypeOf(b)
	if aType != bType {
		return []DiffEntry{{Path: path, Kind: KindTypeMismatch, ValueA: a, ValueB: b}}
	}

	if !reflect.DeepEqual(a, b) {
		return []DiffEntry{{Path: path, Kind: KindValueMismatch, ValueA: a, ValueB: b}}
	}

	return nil
}

// joinPath builds a dot-notation path. If the parent path is empty,
// returns the key alone (no leading dot).
func joinPath(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + "." + key
}
