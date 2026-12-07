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
// It returns true if any differences were found, false otherwise.
func CompareSlices[T Diffable[T]](
	self []T,
	other []T,
	diffs *Result,
) bool {
	lenSelf := len(self)
	lenOther := len(other)

	for i := range max(lenSelf, lenOther) {
		// Extra items in other but not self
		if i >= lenSelf {
			diffs.AddIndexf(i, "<extra>")
			continue
		}

		// Extra items in self but not other
		if i >= lenOther {
			diffs.AddIndexf(i, "<missing>")
			continue
		}

		self[i].DiffWith(other[i], diffs.ForIndex(i))
	}

	return diffs.Changed()
}

// CompareSlicesByKey compares two slices of Diffable items using a key function to identify items.
// It sorts copies of the slices, pairing repeated keys in their original relative order.
// It returns true if any differences were found, false otherwise.
func CompareSlicesByKey[T Diffable[T]](
	self []T,
	other []T,
	keyFunc func(T) string,
	diffs *Result,
) bool {
	self = slices.Clone(self)
	other = slices.Clone(other)
	compare := func(left T, right T) int {
		return cmp.Compare(keyFunc(left), keyFunc(right))
	}
	slices.SortStableFunc(self, compare)
	slices.SortStableFunc(other, compare)

	selfIndex, otherIndex := 0, 0
	for selfIndex < len(self) && otherIndex < len(other) {
		selfKey := keyFunc(self[selfIndex])
		otherKey := keyFunc(other[otherIndex])
		switch cmp.Compare(selfKey, otherKey) {
		case -1:
			diffs.AddKeyf(selfKey, "<missing>")
			selfIndex++
		case 1:
			diffs.AddKeyf(otherKey, "<extra>")
			otherIndex++
		default:
			self[selfIndex].DiffWith(other[otherIndex], diffs.ForKey(selfKey))
			selfIndex++
			otherIndex++
		}
	}

	for ; selfIndex < len(self); selfIndex++ {
		diffs.AddKeyf(keyFunc(self[selfIndex]), "<missing>")
	}

	for ; otherIndex < len(other); otherIndex++ {
		diffs.AddKeyf(keyFunc(other[otherIndex]), "<extra>")
	}

	return diffs.Changed()
}

// CompareStringSlices compares two slices of string in order and records any differences.
// It returns true if any differences were found, false otherwise.
func CompareStringSlices(
	self []string,
	other []string,
	diffs *Result,
) bool {
	return compareSlicesCore(
		self,
		other,
		diffs,
		func(selfItem string, otherItem string) bool {
			return selfItem == otherItem
		},
		`expected "%s", got "%s"`,
	)
}

// CompareIntSlices compares two slices of int in order and records any differences.
// It returns true if any differences were found, false otherwise.
func CompareIntSlices(
	self []int,
	other []int,
	diffs *Result,
) bool {
	return compareSlicesCore(
		self,
		other,
		diffs,
		func(selfItem int, otherItem int) bool {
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
	diffs *Result,
	equalFunc func(selfItem T, otherItem T) bool,
	format string,
) bool {
	lenSelf := len(self)
	lenOther := len(other)

	for i := range max(lenSelf, lenOther) {
		// Extra items in other but not self
		if i >= lenSelf {
			diffs.AddIndexf(i, "<extra>")
			continue
		}

		// Extra items in self but not other
		if i >= lenOther {
			diffs.AddIndexf(i, "<missing>")
			continue
		}

		if !equalFunc(self[i], other[i]) {
			diffs.AddIndexf(i, format, self[i], other[i])
		}
	}

	return diffs.Changed()
}
