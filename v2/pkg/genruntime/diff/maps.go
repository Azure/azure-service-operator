/*
* Copyright (c) Microsoft Corporation.
* Licensed under the MIT license.
 */

package diff

// CompareMapsOfDiffable compares two maps of Diffable items and records any differences.
// It returns true if any differences were found, false otherwise.
func CompareMapsOfDiffable[T Diffable[T]](
	self map[string]T,
	other map[string]T,
	diffs *Result,
) bool {
	// Check each key in self against other and record differences.
	for key, selfItem := range self {
		if otherItem, ok := other[key]; ok {
			selfItem.DiffWith(otherItem, diffs.ForKey(key))
		} else {
			diffs.AddKeyf(key, "<missing>")
		}
	}

	// Check for keys in other that are missing in self.
	for key := range other {
		if _, ok := self[key]; !ok {
			diffs.AddKeyf(key, "<extra>")
		}
	}

	return diffs.Changed()
}

// CompareMapsOfStrings compares two maps of strings and records any differences.
// It returns true if any differences were found, false otherwise.
func CompareMapsOfStrings(
	self map[string]string,
	other map[string]string,
	diffs *Result,
) bool {
	return compareMapsCore(
		self,
		other,
		diffs,
		func(selfItem string, otherItem string) bool {
			return selfItem == otherItem
		},
		"expected %q, got %q",
	)
}

// CompareMapsOfInts compares two maps of ints and records any differences.
// It returns true if any differences were found, false otherwise.
func CompareMapsOfInts(
	self map[string]int,
	other map[string]int,
	diffs *Result,
) bool {
	return compareMapsCore(
		self,
		other,
		diffs,
		func(selfItem int, otherItem int) bool {
			return selfItem == otherItem
		},
		"expected %d, got %d",
	)
}

// compareMapsCore compares two maps of any type keyed by string and records any differences.
// It returns true if any differences were found, false otherwise.
func compareMapsCore[T any](
	self map[string]T,
	other map[string]T,
	diffs *Result,
	equalFunc func(selfItem T, otherItem T) bool,
	format string,
) bool {
	// Check each key in self against other and record differences.
	for key, selfItem := range self {
		if otherItem, ok := other[key]; ok {
			if !equalFunc(selfItem, otherItem) {
				diffs.AddKeyf(key, format, selfItem, otherItem)
			}
		} else {
			diffs.AddKeyf(key, "<missing>")
		}
	}

	// Check for keys in other that are missing in self.
	for key := range other {
		if _, ok := self[key]; !ok {
			diffs.AddKeyf(key, "<extra>")
		}
	}

	return diffs.Changed()
}
