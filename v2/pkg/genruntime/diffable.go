/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

// Diffable is an object that can be diffed against another object of the same type.
type Diffable[T any] interface {
	// DiffWith allows instances of T to be compared to each other.
	// other is the instance to compare against.
	// path is the property path to reach the current comparison. JSON/YAML style paths are used, not Go struct paths.
	// diffs is collection, keyed by property path, of differences identified.
	// Returns true if the two instances compare as the same.
	// Returns false, and populates diffs if they are different.
	DiffWith(other T, diffs DifferenceResult) bool
}
