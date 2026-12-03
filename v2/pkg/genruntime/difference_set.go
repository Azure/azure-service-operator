/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

import "fmt"

// DifferenceSet is a collection of property differences, keyed by property path.
type DifferenceSet map[string]string

// NewDifferenceSet creates a new, empty DifferenceSet.
func NewDifferenceSet() DifferenceSet {
	return make(DifferenceSet)
}

var _ DifferenceResult = DifferenceSet(nil)

// Add records a difference at the specified property path.
func (d DifferenceSet) Add(path string, self string, other string) {
	d[path] = fmt.Sprintf("expected %q, got %q", self, other)
}

// ForProperty returns a new DifferenceRecorder instance scoped to the specified property.
// property is the name of the new subproperty being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (d DifferenceSet) ForProperty(property string) DifferenceResult {
	return &propertyDifferenceResult{
		parent:       d,
		propertyPath: property,
	}
}

// ForIndex returns a new DifferenceRecorder instance scoped to the specified index within a collection property.
// index is the index within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (d DifferenceSet) ForIndex(index string) DifferenceResult {
	return &propertyDifferenceResult{
		parent:       d,
		propertyPath: "[" + index + "]",
	}
}

// Changed returns true if any differences have been recorded.
func (d DifferenceSet) Changed() bool {
	return len(d) > 0
}
