/*
* Copyright (c) Microsoft Corporation.
* Licensed under the MIT license.
 */

package genruntime

// DiffMap compares two maps of Diffable items and records any differences.
// It returns true if any differences were found, false otherwise.
func DiffMap[T Diffable[T]](
	self map[string]T,
	other map[string]T,
	diffs DifferenceResult,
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
