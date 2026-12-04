/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

import "strconv"

// DifferenceResult is an accumulator used to collect differences between two instances of a Diffable type.
type DifferenceResult interface {
	// AddPropertyf records a difference for the specified property path.
	// property is the relative path from the current property scope.
	// format is a format string describing the difference.
	// args are the arguments to be formatted according to the format string.
	AddPropertyf(property string, format string, args ...any)

	// AddKeyf records a difference for the specified key
	// key is the key within the collection
	// format is a format string describing the difference.
	// args are the arguments to be formatted according to the format string.
	AddKeyf(key string, format string, args ...any)

	// AddIndexf records a difference for the specified index.
	// index is the index within the collection.
	// format is a format string describing the difference.
	// args are the arguments to be formatted according to the format string.
	AddIndexf(index int, format string, args ...any)

	// ForProperty returns a new DifferenceRecorder instance scoped to the specified nested property.
	// property is the name of the new nested property being scoped to.
	// Both the current and returned implementations share underlying storage for the set of differences.
	ForProperty(property string) DifferenceResult

	// ForKey returns a new DifferenceRecorder instance scoped to the specified key.
	// key is the key within the collection being scoped to.
	// Both the current and returned implementations share underlying storage for the set of differences.
	ForKey(key string) DifferenceResult

	// ForIndex returns a new DifferenceRecorder instance scoped to the specified index within a collection property.
	// index is the index within the collection being scoped to.
	// Both the current and returned implementations share underlying storage for the set of differences.
	ForIndex(index int) DifferenceResult

	// Changed returns true if any differences have been recorded.
	Changed() bool
}

var _ DifferenceResult = &propertyDifferenceResult{}

type propertyDifferenceResult struct {
	differences *DifferenceSet // underlying storage for differences
	scope       string         // the property path this recorder is scoped to (never an empty string)
	changed     bool           // indicates if any differences have been recorded for this property path
}

// AddPropertyf records a difference for the specified property path.
// property is the relative path from the current property scope.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *propertyDifferenceResult) AddPropertyf(property string, format string, args ...any) {
	s.differences.AddPropertyf(s.propertyPath(property), format, args...)
	s.changed = true
}

// AddKeyf records a difference for the specified key
// key is the key within the collection
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *propertyDifferenceResult) AddKeyf(key string, format string, args ...any) {
	// We use AddPropertyf because the full property path has already been constructed with the key.
	s.differences.AddPropertyf(s.keyPath(key), format, args...)
	s.changed = true
}

// AddIndexf records a difference for the specified index.
// index is the index within the collection.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *propertyDifferenceResult) AddIndexf(index int, format string, args ...any) {
	// We use AddPropertyf because the full property path has already been constructed with the index.
	s.differences.AddPropertyf(s.indexPath(index), format, args...)
	s.changed = true
}

// ForProperty returns a new DifferenceRecorder instance scoped to the specified nested property.
// property is the name of the new nested property being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *propertyDifferenceResult) ForProperty(property string) DifferenceResult {
	return &propertyDifferenceResult{
		differences: s.differences,
		scope:       s.propertyPath(property),
	}
}

// ForKey returns a new DifferenceRecorder instance scoped to the specified key.
// key is the key within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *propertyDifferenceResult) ForKey(key string) DifferenceResult {
	return &propertyDifferenceResult{
		differences: s.differences,
		scope:       s.keyPath(key),
	}
}

// ForIndex returns a new DifferenceRecorder instance scoped to the specified index within a collection property.
// index is the index within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *propertyDifferenceResult) ForIndex(index int) DifferenceResult {
	return &propertyDifferenceResult{
		differences: s.differences,
		scope:       s.indexPath(index),
	}
}

// Changed returns true if any differences have been recorded for this property path.
func (s *propertyDifferenceResult) Changed() bool {
	return s.changed
}

func (s *propertyDifferenceResult) propertyPath(property string) string {
	return s.scope + "." + property
}

func (s *propertyDifferenceResult) indexPath(index int) string {
	return s.scope + "[" + strconv.Itoa(index) + "]"
}

func (s *propertyDifferenceResult) keyPath(key string) string {
	return s.scope + "[" + key + "]"
}
