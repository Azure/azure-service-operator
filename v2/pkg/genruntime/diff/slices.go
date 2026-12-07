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
	diffs Result,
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
	diffs Result,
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
	diffs Result,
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

		if self[i] != other[i] {
			diffs.AddIndexf(i, `expected "%s", got "%s"`, self[i], other[i])
		}
	}

	return diffs.Changed()
}

// CompareIntSlices compares two slices of int in order and records any differences.
// It returns true if any differences were found, false otherwise.
func CompareIntSlices(
	self []int,
	other []int,
	diffs Result,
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

		if self[i] != other[i] {
			diffs.AddIndexf(i, "expected %d, got %d", self[i], other[i])
		}
	}

	return diffs.Changed()
}
