/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestDiffMap_WhenBothMapsAreEmpty_ShouldNotBeChanged(t *testing.T) {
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
				diffs := NewDifferenceSet()

				changed := CompareMapsOfDiffable(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestDiffMap_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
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
	diffs := NewDifferenceSet()

	changed := CompareMapsOfDiffable(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestDiffMap_WhenMatchingItemsDiffer_ShouldRecordDifferenceAtTheirKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first": NewFakeDiffable("a", "before"),
	}
	other := map[string]*FakeDiffable{
		"first": NewFakeDiffable("a", "after"),
	}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfDiffable(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first].Path": "expected before, got after",
	}))
}

func TestDiffMap_WhenOtherIsMissingKeys_ShouldRecordEachMissingKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	other := map[string]*FakeDiffable{
		"first": NewFakeDiffable("f", "first"),
	}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfDiffable(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<missing>",
	}))
}

func TestDiffMap_WhenOtherHasAdditionalKeys_ShouldRecordEachExtraKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first": NewFakeDiffable("f", "first"),
	}
	other := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfDiffable(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<extra>",
	}))
}

func TestDiffMap_WhenMapsHaveDifferentKeys_ShouldRecordMissingAndExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"self-only": NewFakeDiffable("s", "self"),
	}
	other := map[string]*FakeDiffable{
		"other-only": NewFakeDiffable("o", "other"),
	}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfDiffable(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[other-only]": "<extra>",
		"[self-only]":  "<missing>",
	}))
}

func TestDiffMap_WhenSelfIsNil_ShouldRecordAllOtherKeysAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfDiffable(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestDiffMap_WhenOtherIsNil_ShouldRecordAllSelfKeysAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first":  NewFakeDiffable("f", "first"),
		"second": NewFakeDiffable("s", "second"),
	}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfDiffable(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}

func TestCompareMapsOfStrings_WhenBothMapsAreEmpty_ShouldNotBeChanged(t *testing.T) {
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
				diffs := NewDifferenceSet()

				changed := CompareMapsOfStrings(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareMapsOfStrings_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "", "second": "value"}
	other := map[string]string{"first": "", "second": "value"}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfStrings(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestCompareMapsOfStrings_WhenMatchingItemsDiffer_ShouldRecordDifferencesAtTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "", "second": "before", "unchanged": "value"}
	other := map[string]string{"first": "after", "second": "", "unchanged": "value"}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfStrings(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  `expected "", got "after"`,
		"[second]": `expected "before", got ""`,
	}))
}

func TestCompareMapsOfStrings_WhenOtherIsMissingKeys_ShouldRecordEachMissingKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "value", "second": "", "third": "third-value"}
	other := map[string]string{"first": "value"}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfStrings(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<missing>",
		"[third]":  "<missing>",
	}))
}

func TestCompareMapsOfStrings_WhenOtherHasAdditionalKeys_ShouldRecordEachExtraKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "value"}
	other := map[string]string{"first": "value", "second": "", "third": "third-value"}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfStrings(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<extra>",
		"[third]":  "<extra>",
	}))
}

func TestCompareMapsOfStrings_WhenMapsHaveDifferentKeys_ShouldRecordMissingAndExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"self-only": "value"}
	other := map[string]string{"other-only": "value"}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfStrings(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[other-only]": "<extra>",
		"[self-only]":  "<missing>",
	}))
}

func TestCompareMapsOfStrings_WhenSelfIsNil_ShouldRecordAllOtherKeysAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := map[string]string{"first": "", "second": "value"}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfStrings(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestCompareMapsOfStrings_WhenOtherIsNil_ShouldRecordAllSelfKeysAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]string{"first": "", "second": "value"}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfStrings(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}

func TestCompareMapsOfInts_WhenBothMapsAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string]map[string]int{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := CompareMapsOfInts(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareMapsOfInts_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"first": 0, "second": -1, "third": 2}
	other := map[string]int{"first": 0, "second": -1, "third": 2}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfInts(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestCompareMapsOfInts_WhenMatchingItemsDiffer_ShouldRecordDifferencesAtTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"first": 0, "second": -2, "unchanged": 3}
	other := map[string]int{"first": 1, "second": 0, "unchanged": 3}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfInts(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "expected 0, got 1",
		"[second]": "expected -2, got 0",
	}))
}

func TestCompareMapsOfInts_WhenOtherIsMissingKeys_ShouldRecordEachMissingKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"first": 1, "second": 0, "third": -3}
	other := map[string]int{"first": 1}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfInts(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<missing>",
		"[third]":  "<missing>",
	}))
}

func TestCompareMapsOfInts_WhenOtherHasAdditionalKeys_ShouldRecordEachExtraKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"first": 1}
	other := map[string]int{"first": 1, "second": 0, "third": -3}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfInts(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<extra>",
		"[third]":  "<extra>",
	}))
}

func TestCompareMapsOfInts_WhenMapsHaveDifferentKeys_ShouldRecordMissingAndExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"self-only": 1}
	other := map[string]int{"other-only": 1}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfInts(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[other-only]": "<extra>",
		"[self-only]":  "<missing>",
	}))
}

func TestCompareMapsOfInts_WhenSelfIsNil_ShouldRecordAllOtherKeysAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := map[string]int{"first": 0, "second": -1}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfInts(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestCompareMapsOfInts_WhenOtherIsNil_ShouldRecordAllSelfKeysAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]int{"first": 0, "second": -1}
	diffs := NewDifferenceSet()

	changed := CompareMapsOfInts(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}
