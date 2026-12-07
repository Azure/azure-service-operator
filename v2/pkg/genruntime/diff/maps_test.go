/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

import (
	"maps"
	"testing"

	. "github.com/onsi/gomega"
)

func TestCompareMapsOfDiffable_WhenBothMapsAreEmpty_ShouldReturnNil(t *testing.T) {
	t.Parallel()

	cases := map[string]map[string]*FakeDiffable{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				result := CompareMapsOfDiffable(self, other)

				g.Expect(result).To(BeNil())
			})
		}
	}
}

func TestCompareMapsOfDiffable_WhenItemsAreEqual_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	other := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	result := CompareMapsOfDiffable(self, other)

	g.Expect(result).To(BeNil())
}

func TestCompareMapsOfDiffable_WhenMatchingItemsDiffer_ShouldReportPropertyDifferencesAtTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first": NewFakeDiffable("a", "before"),
	}
	other := map[string]*FakeDiffable{
		"first": NewFakeDiffable("a", "after"),
	}
	result := CompareMapsOfDiffable(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first].Path": "expected before, got after",
	}))
}

func TestCompareMapsOfDiffable_WhenOtherIsMissingKeys_ShouldReportEachMissingKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	other := map[string]*FakeDiffable{
		"first": NewFakeDiffable("f", "first"),
	}
	result := CompareMapsOfDiffable(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[second]": "<missing>",
	}))
}

func TestCompareMapsOfDiffable_WhenOtherHasAdditionalKeys_ShouldReportEachExtraKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first": NewFakeDiffable("f", "first"),
	}
	other := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	result := CompareMapsOfDiffable(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[second]": "<extra>",
	}))
}

func TestCompareMapsOfDiffable_WhenMapsHaveDifferentKeys_ShouldReportMissingAndExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"self-only": NewFakeDiffable("s", "self"),
	}
	other := map[string]*FakeDiffable{
		"other-only": NewFakeDiffable("o", "other"),
	}
	result := CompareMapsOfDiffable(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[other-only]": "<extra>",
		"[self-only]":  "<missing>",
	}))
}

func TestCompareMapsOfDiffable_WhenSelfIsNil_ShouldReportAllOtherKeysAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	result := CompareMapsOfDiffable(nil, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestCompareMapsOfDiffable_WhenOtherIsNil_ShouldReportAllSelfKeysAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	result := CompareMapsOfDiffable(self, nil)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}

func TestCompareMapsOfStrings_WhenBothMapsAreEmpty_ShouldReturnNil(t *testing.T) {
	t.Parallel()

	cases := map[string]map[string]string{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				result := CompareMapsOfStrings(self, other)

				g.Expect(result).To(BeNil())
			})
		}
	}
}

func TestCompareMapsOfStrings_WhenItemsAreEqual_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "", "second": "value"}
	other := map[string]string{"first": "", "second": "value"}
	result := CompareMapsOfStrings(self, other)

	g.Expect(result).To(BeNil())
}

func TestCompareMapsOfStrings_WhenMatchingItemsDiffer_ShouldReportDifferencesAtTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "", "second": "before", "unchanged": "value"}
	other := map[string]string{"first": "after", "second": "", "unchanged": "value"}
	result := CompareMapsOfStrings(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  `expected "", got "after"`,
		"[second]": `expected "before", got ""`,
	}))
}

func TestCompareMapsOfStrings_WhenOtherIsMissingKeys_ShouldReportEachMissingKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "value", "second": "", "third": "third-value"}
	other := map[string]string{"first": "value"}
	result := CompareMapsOfStrings(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[second]": "<missing>",
		"[third]":  "<missing>",
	}))
}

func TestCompareMapsOfStrings_WhenOtherHasAdditionalKeys_ShouldReportEachExtraKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "value"}
	other := map[string]string{"first": "value", "second": "", "third": "third-value"}
	result := CompareMapsOfStrings(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[second]": "<extra>",
		"[third]":  "<extra>",
	}))
}

func TestCompareMapsOfStrings_WhenMapsHaveDifferentKeys_ShouldReportMissingAndExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"self-only": "value"}
	other := map[string]string{"other-only": "value"}
	result := CompareMapsOfStrings(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[other-only]": "<extra>",
		"[self-only]":  "<missing>",
	}))
}

func TestCompareMapsOfStrings_WhenSelfIsNil_ShouldReportAllOtherKeysAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := map[string]string{"first": "", "second": "value"}
	result := CompareMapsOfStrings(nil, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestCompareMapsOfStrings_WhenOtherIsNil_ShouldReportAllSelfKeysAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "", "second": "value"}
	result := CompareMapsOfStrings(self, nil)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}

func TestCompareMapsOfInts_WhenItemsAreEqual_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"first": 0, "second": -1, "third": 2}
	other := map[string]int{"first": 0, "second": -1, "third": 2}
	result := CompareMapsOfInts(self, other)

	g.Expect(result).To(BeNil())
}

func TestCompareMapsOfInts_WhenMatchingItemsDiffer_ShouldReportDifferencesAtTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"first": 0, "second": -2, "unchanged": 3}
	other := map[string]int{"first": 1, "second": 0, "unchanged": 3}
	result := CompareMapsOfInts(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  "expected 0, got 1",
		"[second]": "expected -2, got 0",
	}))
}
