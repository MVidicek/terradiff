package diff

import (
	"fmt"
	"math"
	"reflect"
)

// CompareAttributes checks all properties between two feature property maps and
// returns a list of fields that differ. Properties that exist in one map but not
// the other are reported as changes (with nil for the missing side).
func CompareAttributes(propsA, propsB map[string]interface{}) []AttributeChange {
	if propsA == nil && propsB == nil {
		return nil
	}
	if propsA == nil {
		propsA = make(map[string]interface{})
	}
	if propsB == nil {
		propsB = make(map[string]interface{})
	}

	var changes []AttributeChange

	// Check all keys in A.
	for key, valA := range propsA {
		valB, exists := propsB[key]
		if !exists {
			changes = append(changes, AttributeChange{
				Field:    key,
				OldValue: valA,
				NewValue: nil,
			})
			continue
		}
		if !valuesEqual(valA, valB) {
			changes = append(changes, AttributeChange{
				Field:    key,
				OldValue: valA,
				NewValue: valB,
			})
		}
	}

	// Check for keys only in B.
	for key, valB := range propsB {
		if _, exists := propsA[key]; !exists {
			changes = append(changes, AttributeChange{
				Field:    key,
				OldValue: nil,
				NewValue: valB,
			})
		}
	}

	return changes
}

// valuesEqual compares two property values with type coercion. JSON numbers
// may deserialize as float64, int, or string depending on context. This
// function normalizes numeric types before comparison.
func valuesEqual(a, b interface{}) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	// Try numeric comparison with coercion.
	na, okA := toNumber(a)
	nb, okB := toNumber(b)
	if okA && okB {
		return math.Abs(na-nb) < 1e-9
	}

	// Try string comparison with coercion.
	sa, okA := toString(a)
	sb, okB := toString(b)
	if okA && okB {
		return sa == sb
	}

	// Fall back to deep equality.
	return reflect.DeepEqual(a, b)
}

// toNumber attempts to convert a value to float64.
func toNumber(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	default:
		return 0, false
	}
}

// toString converts a value to its string representation if it's a string type.
func toString(v interface{}) (string, bool) {
	switch s := v.(type) {
	case string:
		return s, true
	case []byte:
		return string(s), true
	case fmt.Stringer:
		return s.String(), true
	default:
		return "", false
	}
}
