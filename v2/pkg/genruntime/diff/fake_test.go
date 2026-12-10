/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

// Diffable is an object that can be diffed against another object of the same type.
type FakeDiffable struct {
	Id   string
	Path string
}

func NewFakeDiffable(id string, path string) *FakeDiffable {
	return &FakeDiffable{
		Id:   id,
		Path: path,
	}
}

func (f *FakeDiffable) DiffWith(other *FakeDiffable) *Result {
	result := NewResult()
	if f.Id != other.Id {
		result.AddPropertyf("Id", "expected %s, got %s", f.Id, other.Id)
	}

	if f.Path != other.Path {
		result.AddPropertyf("Path", "expected %s, got %s", f.Path, other.Path)
	}

	if result.Empty() {
		return nil
	}

	return result
}
