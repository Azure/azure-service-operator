/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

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
// It returns true if any differences were found, false otherwise.
func CompareSlicesByKey[T Diffable[T]](
	self []T,
	other []T,
	keyFunc func(T) string,
	diffs *Result,
) bool {
	// Create a map of all our items
	selfMap := make(map[string]T, len(self))
	for _, item := range self {
		selfMap[keyFunc(item)] = item
	}

	// Create a map of all other items
	otherMap := make(map[string]T, len(other))
	for _, item := range other {
		otherMap[keyFunc(item)] = item
	}

	// Compare the maps
	return CompareMapsOfDiffable(selfMap, otherMap, diffs)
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
		`expected "%s", got "%s"`)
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
		"expected %d, got %d")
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
