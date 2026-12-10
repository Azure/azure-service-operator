/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

import (
	"cmp"
	"slices"
)

// CompareSlices compares two slices of Diffable items in order and records any differences.
// Returns a Result capturing the differences, or nil if there are no differences.
func CompareSlices[T Diffable[T]](
	self []T,
	other []T,
) *Result {
	return CompareSlicesByFunc(self, other, func(selfItem T, otherItem T) *Result {
		return selfItem.DiffWith(otherItem)
	})
}

// CompareSlicesByFunc compares two slices in order using comparison for matching indices.
// Returns a Result capturing the differences, or nil if there are no differences.
func CompareSlicesByFunc[T any](
	self []T,
	other []T,
	comparison func(T, T) *Result,
) *Result {
	lenSelf := len(self)
	lenOther := len(other)

	result := NewResult()
	for i := range max(lenSelf, lenOther) {
		// Extra items in other but not self
		if i >= lenSelf {
			result.AddIndexf(i, "<extra>")
			continue
		}

		// Extra items in self but not other
		if i >= lenOther {
			result.AddIndexf(i, "<missing>")
			continue
		}

		result.AddIndexDiff(i, comparison(self[i], other[i]))
	}

	if result.Empty() {
		return nil
	}

	return result
}

// CompareSlicesByKey compares two slices of Diffable items using a key function to identify items.
// It sorts copies of the slices, pairing repeated keys in their original relative order.
func CompareSlicesByKey[T Diffable[T]](
	self []T,
	other []T,
	keyFunc func(T) string,
) *Result {
	self = slices.Clone(self)
	other = slices.Clone(other)
	compare := func(left T, right T) int {
		return cmp.Compare(keyFunc(left), keyFunc(right))
	}
	slices.SortStableFunc(self, compare)
	slices.SortStableFunc(other, compare)

	result := NewResult()
	selfIndex, otherIndex := 0, 0
	for selfIndex < len(self) && otherIndex < len(other) {
		selfKey := keyFunc(self[selfIndex])
		otherKey := keyFunc(other[otherIndex])
		switch cmp.Compare(selfKey, otherKey) {
		case -1:
			result.AddKeyf(selfKey, "<missing>")
			selfIndex++
		case 1:
			result.AddKeyf(otherKey, "<extra>")
			otherIndex++
		default:
			result.AddKeyDiff(selfKey, self[selfIndex].DiffWith(other[otherIndex]))
			selfIndex++
			otherIndex++
		}
	}

	for ; selfIndex < len(self); selfIndex++ {
		result.AddKeyf(keyFunc(self[selfIndex]), "<missing>")
	}

	for ; otherIndex < len(other); otherIndex++ {
		result.AddKeyf(keyFunc(other[otherIndex]), "<extra>")
	}

	if result.Empty() {
		return nil
	}

	return result
}

// CompareStringSlices compares two slices of string in order and records any differences.
func CompareStringSlices(
	self []string,
	other []string,
) *Result {
	return compareSlicesCore(
		self,
		other,
		func(selfItem string, otherItem string) bool {
			return selfItem == otherItem
		},
		`expected "%s", got "%s"`,
	)
}

type intlike interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// CompareIntSlices compares two slices of int in order and records any differences.
func CompareIntSlices[T intlike](
	self []T,
	other []T,
) *Result {
	return compareSlicesCore(
		self,
		other,
		func(selfItem T, otherItem T) bool {
			return selfItem == otherItem
		},
		"expected %d, got %d",
	)
}

// compareSlicesCore is an internal helper function to compare two slices in order and record any differences.
// It is used internally by other slice comparison functions to avoid code duplication.
func compareSlicesCore[T any](
	self []T,
	other []T,
	equalFunc func(selfItem T, otherItem T) bool,
	format string,
) *Result {
	result := NewResult()
	lenSelf := len(self)
	lenOther := len(other)

	for i := range max(lenSelf, lenOther) {
		// Extra items in other but not self
		if i >= lenSelf {
			result.AddIndexf(i, "<extra>")
			continue
		}

		// Extra items in self but not other
		if i >= lenOther {
			result.AddIndexf(i, "<missing>")
			continue
		}

		if !equalFunc(self[i], other[i]) {
			result.AddIndexf(i, format, self[i], other[i])
		}
	}

	if result.Empty() {
		return nil
	}

	return result
}
