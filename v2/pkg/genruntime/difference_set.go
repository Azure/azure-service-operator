/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

import "fmt"

// DifferenceSet is a collection of property differences, keyed by property path.
type DifferenceSet struct {
	differences map[string]string
}

// NewDifferenceSet creates a new, empty DifferenceSet.
func NewDifferenceSet() *DifferenceSet {
	return &DifferenceSet{
		differences: make(map[string]string),
	}
}

var _ DifferenceResult = &DifferenceSet{}

// AddPropertyf records a difference for the specified property path.
// property is the relative path from the current property scope.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *DifferenceSet) AddPropertyf(property string, format string, args ...any) {
	s.differences[property] = fmt.Sprintf(format, args...)
}

// AddKeyf records a difference for the specified key
// key is the key within the collection
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *DifferenceSet) AddKeyf(key string, format string, args ...any) {
	key = fmt.Sprintf("[%s]", key)
	s.differences[key] = fmt.Sprintf(format, args...)
}

// AddIndexf records a difference for the specified index.
// index is the index within the collection.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *DifferenceSet) AddIndexf(index int, format string, args ...any) {
	key := fmt.Sprintf("[%d]", index)
	s.differences[key] = fmt.Sprintf(format, args...)
}

// ForProperty returns a new DifferenceRecorder instance scoped to the specified nested property.
// property is the name of the new nested property being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *DifferenceSet) ForProperty(property string) DifferenceResult {
	return &propertyDifferenceResult{
		differences: s,
		scope:       property,
	}
}

// ForKey returns a new DifferenceRecorder instance scoped to the specified key.
// key is the key within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *DifferenceSet) ForKey(key string) DifferenceResult {
	return &propertyDifferenceResult{
		differences: s,
		scope:       s.keyPath(key),
	}
}

// ForIndex returns a new DifferenceRecorder instance scoped to the specified index within a collection property.
// index is the index within the collection being scoped to.
// Both the current and returned implementations share underlying storage for the set of differences.
func (s *DifferenceSet) ForIndex(index int) DifferenceResult {
	return &propertyDifferenceResult{
		differences: s,
		scope:       s.indexPath(index),
	}
}

// Changed returns true if any differences have been recorded.
func (d *DifferenceSet) Changed() bool {
	return len(d.differences) > 0
}

func (s *DifferenceSet) keyPath(key string) string {
	return fmt.Sprintf("[%s]", key)
}

func (s *DifferenceSet) indexPath(index int) string {
	return fmt.Sprintf("[%d]", index)
}
