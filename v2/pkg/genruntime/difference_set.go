/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

// DifferenceSet is a collection of property differences, keyed by property path.
type DifferenceSet map[string]PropertyDiff

// NewDifferenceSet creates a new, empty DifferenceSet.
func NewDifferenceSet() DifferenceSet {
	return make(DifferenceSet)
}

var _ DifferenceResult = DifferenceSet(nil)

// Add records a difference at the specified property path.
func (d DifferenceSet) Add(path string, self string, other string) {
	d[path] = PropertyDiff{
		Self:  self,
		Other: other,
	}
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

// PropertyDiff represents a difference between two values of the same property.
type PropertyDiff struct {
	// Self is the value of the property in the current instance.
	Self string
	// Other is the value of the property in the other instance being compared.
	Other string
}
