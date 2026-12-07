/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

// Diffable is an object that can be diffed against another object of the same type.
// other is the instance to compare against.
// diffs is an accumulator for recording differences between the two instances.
type Diffable[T any] interface {
	// DiffWith allows instances of T to be compared to each other.
	// other is the instance to compare against.
	// path is the property path to reach the current comparison. JSON/YAML style paths are used, not Go struct paths.
	// diffs is collection, keyed by property path, of differences identified.
	DiffWith(other T, diffs *Result)
}
