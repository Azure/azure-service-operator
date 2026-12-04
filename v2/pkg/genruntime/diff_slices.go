/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

// DiffOrderedSlices compares two slices of Diffable items in order and records any differences.
// It returns true if any differences were found, false otherwise.
func DiffOrderedSlices[T Diffable[T]](
	self []T,
	other []T,
	diffs DifferenceResult,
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

// DiffSlicesWithKeyFunc compares two slices of Diffable items using a key function to identify items.
// It returns true if any differences were found, false otherwise.
func DiffSlicesWithKeyFunc[T Diffable[T]](
	self []T,
	other []T,
	keyFunc func(T) string,
	diffs DifferenceResult,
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
	return DiffMap(selfMap, otherMap, diffs)
}
