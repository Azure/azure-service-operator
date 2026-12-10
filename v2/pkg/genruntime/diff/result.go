/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

import (
	"fmt"
	"iter"
	"strconv"
	"strings"
)

// Result contains a record of the differences between two instances of a Diffable type.
// Nested differences are captured with nested results, forming a tree structure.
type Result struct {
	differences map[string]string  // differences found, keyed by property, index, or key
	children    map[string]*Result // nested differences for sub-properties
}

func NewResult() *Result {
	// To minimize memory usage, we initialize the maps lazily.
	return &Result{}
}

// AddPropertyf records a difference for the specified property.
// property is name of the property.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) AddPropertyf(property string, format string, args ...any) {
	s.addDifference(property, format, args...)
}

// AddPropertyDiff records a nested difference for the specified property.
// property is the name of the property.
// child is the Result instance representing the nested differences.
func (s *Result) AddPropertyDiff(property string, child *Result) {
	s.addChild(property, child)
}

// AddKeyf records a difference for the specified key
// key is the key within the collection
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) AddKeyf(key string, format string, args ...any) {
	s.addDifference(s.key(key), format, args...)
}

// AddKeyDiff records a nested difference for the specified key.
// key is the key within the collection.
// child is the Result instance representing the nested differences.
func (s *Result) AddKeyDiff(key string, child *Result) {
	s.addChild(s.key(key), child)
}

// AddIndexf records a difference for the specified index.
// index is the index within the collection.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) AddIndexf(index int, format string, args ...any) {
	s.addDifference(s.index(index), format, args...)
}

// AddIndexDiff records a nested difference for the specified index.
// index is the index within the collection.
// child is the Result instance representing the nested differences.
func (s *Result) AddIndexDiff(index int, child *Result) {
	s.addChild(s.index(index), child)
}

// Empty returns true if no differences have been recorded
func (s *Result) Empty() bool {
	return len(s.differences) == 0 && len(s.children) == 0
}

func (s *Result) index(index int) string {
	return "[" + strconv.Itoa(index) + "]"
}

func (s *Result) key(key string) string {
	return "[" + key + "]"
}

// addDifference records a difference for the specified path, index, or key.
// scope identifies the path, index, or key for which the difference is being recorded.
// format is a format string describing the difference.
// args are the arguments to be formatted according to the format string.
func (s *Result) addDifference(scope string, format string, args ...any) {
	if s.differences == nil {
		s.differences = make(map[string]string)
	}

	s.differences[s.uniqueKey(scope)] = fmt.Sprintf(format, args...)
}

// addChild records a child Result for the specified scope.
// scope identifies the path, index, or key for which the child Result is being recorded.
// child is the Result instance to be added as a child.
func (s *Result) addChild(scope string, child *Result) {
	// No need to capture empty children
	if child == nil || child.Empty() {
		return
	}

	if s.children == nil {
		s.children = make(map[string]*Result)
	}

	s.children[s.uniqueKey(scope)] = child
}

// uniqueKey returns a unique key for the given scope by appending a numeric suffix if necessary.
func (s *Result) uniqueKey(scope string) string {
	// if the key isn't used, we can return it as is.
	_, diffUsesScope := s.differences[scope]
	_, childUsesScope := s.children[scope]
	if !diffUsesScope && !childUsesScope {
		return scope
	}

	// Search to find a unique key by appending a numeric suffix.
	result := scope
	i := 1
	for {
		result = fmt.Sprintf("%s/%d", scope, i)
		_, diffUsesScope = s.differences[result]
		_, childUsesScope = s.children[result]

		if !diffUsesScope && !childUsesScope {
			break
		}

		i++
	}

	return result
}

// All returns an iterator over the differences found.
// First returns results from s.differences, then from s.children.
// Nested paths use dots for properties and brackets for keys and indexes.
// Ordering within each map is unspecified.
// Results are streamed to minimize allocations.
func (s *Result) All() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for path, difference := range s.differences {
			if !yield(path, difference) {
				return
			}
		}

		for scope, child := range s.children {
			for path, difference := range child.All() {
				fullPath := scope
				if !strings.HasPrefix(path, "[") {
					fullPath += "."
				}

				fullPath += path
				if !yield(fullPath, difference) {
					return
				}
			}
		}
	}
}
