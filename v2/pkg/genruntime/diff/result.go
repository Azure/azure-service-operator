/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

import (
	"fmt"
	"iter"
	"maps"
	"strconv"
)

// Result is an accumulator used to collect differences between two instances of a Diffable type.
type Result struct {
	differences map[string]string // underlying storage for differences
	scope       string            // the property path this recorder is scoped to (never an empty string)
}

func NewResult() *Result {
	return &Result{
		differences: make(map[string]string),
		scope:       "",
	}
}

// AddPropertyf records a difference for the specified property path.
// property is the relative path from the current property scope.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) AddPropertyf(property string, format string, args ...any) {
	s.add(s.propertyPath(property), format, args...)
}

// AddKeyf records a difference for the specified key
// key is the key within the collection
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) AddKeyf(key string, format string, args ...any) {
	// We use AddPropertyf because the full property path has already been constructed with the key.
	s.add(s.keyPath(key), format, args...)
}

// AddIndexf records a difference for the specified index.
// index is the index within the collection.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) AddIndexf(index int, format string, args ...any) {
	// We use AddPropertyf because the full property path has already been constructed with the index.
	s.add(s.indexPath(index), format, args...)
}

// ForProperty returns a new DifferenceRecorder instance scoped to the specified nested property.
// property is the name of the new nested property being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *Result) ForProperty(property string) *Result {
	return &Result{
		differences: s.differences,
		scope:       s.propertyPath(property),
	}
}

// ForKey returns a new DifferenceRecorder instance scoped to the specified key.
// key is the key within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *Result) ForKey(key string) *Result {
	return &Result{
		differences: s.differences,
		scope:       s.keyPath(key),
	}
}

// ForIndex returns a new DifferenceRecorder instance scoped to the specified index within a collection property.
// index is the index within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *Result) ForIndex(index int) *Result {
	return &Result{
		differences: s.differences,
		scope:       s.indexPath(index),
	}
}

// Changed returns true if any differences have been recorded for this property path.
func (s *Result) Changed() bool {
	return len(s.differences) > 0
}

func (s *Result) propertyPath(property string) string {
	return s.scope + "." + property
}

func (s *Result) indexPath(index int) string {
	return s.scope + "[" + strconv.Itoa(index) + "]"
}

func (s *Result) keyPath(key string) string {
	return s.scope + "[" + key + "]"
}

// add records a difference for the specified property path.
// property is the relative path from the current property scope.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) add(property string, format string, args ...any) {
	s.differences[property] = fmt.Sprintf(format, args...)
}

// All returns an iterator over property paths and their differences in unspecified order.
func (s *Result) All() iter.Seq2[string, string] {
	return maps.All(s.differences)
}
