/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

// DifferenceResult is an accumulator used to collect differences between two instances of a Diffable type.
type DifferenceResult interface {
	// Add records a difference at the specified property.
	// property is the name of the property where the difference was found.
	// self is the value of the property in the current instance.
	// other is the value of the property in the other instance being compared.
	Add(property string, self string, other string)

	// ForProperty returns a new DifferenceRecorder instance scoped to the specified property.
	// property is the name of the new subproperty being scoped to.
	// Both the current and returned implementations share underlying storage for the set of differences.
	ForProperty(property string) DifferenceResult

	// ForIndex returns a new DifferenceRecorder instance scoped to the specified index within a collection property.
	// index is the index within the collection being scoped to.
	// Both the current and returned implementations share underlying storage for the set of differences.
	ForIndex(index string) DifferenceResult

	// Changed returns true if any differences have been recorded.
	Changed() bool
}

var _ DifferenceResult = &propertyDifferenceResult{}

type propertyDifferenceResult struct {
	parent       DifferenceSet // underlying storage for differences
	propertyPath string        // the property path this recorder is scoped to
	changed      bool          // indicates if any differences have been recorded for this property path
}

// Add records a difference at the specified property path.
// path is the relative path from the current property scope.
// self is the value of the property in the current instance.
// other is the value of the property in the other instance being compared.
func (s *propertyDifferenceResult) Add(path string, self string, other string) {
	fullPath := s.propertyPath + "." + path
	s.parent.Add(fullPath, self, other)
	s.changed = true
}

// ForProperty returns a new DifferenceRecorder instance scoped to the specified subproperty.
// property is the name of the new subproperty being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *propertyDifferenceResult) ForProperty(property string) DifferenceResult {
	return &propertyDifferenceResult{
		parent:       s.parent,
		propertyPath: s.propertyPath + "." + property,
	}
}

// ForIndex returns a new DifferenceRecorder instance scoped to the specified index within a collection property.
// index is the index within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *propertyDifferenceResult) ForIndex(index string) DifferenceResult {
	return &propertyDifferenceResult{
		parent:       s.parent,
		propertyPath: s.propertyPath + "[" + index + "]",
	}
}

// Changed returns true if any differences have been recorded for this property path.
func (s *propertyDifferenceResult) Changed() bool {
	return s.changed
}
