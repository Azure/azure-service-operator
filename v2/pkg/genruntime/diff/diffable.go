/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

// Diffable is an object that can be diffed against another object of the same type.
type Diffable[T any] interface {
	// DiffWith allows instances of T to be compared to each other.
	// other is the instance to compare against.
	// Returns a (possibly empty) Result capturing the differences between the two instances.
	// Returning nil also indicates no differences.
	DiffWith(other T) *Result
}
