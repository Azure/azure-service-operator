/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestCompareSlices_WhenSlicesAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string][]*FakeDiffable{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := CompareSlices(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareSlices_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	diffs := NewDifferenceSet()

	changed := CompareSlices(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestCompareSlices_WhenItemsDiffer_ShouldRecordDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "changed-second"), NewFakeDiffable("t", "changed-third")}
	diffs := NewDifferenceSet()

	changed := CompareSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1].Path": "expected second, got changed-second",
		"[2].Path": "expected third, got changed-third",
	}))
}

func TestCompareSlices_WhenItemsAreReordered_ShouldRecordDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	other := []*FakeDiffable{NewFakeDiffable("s", "second"), NewFakeDiffable("f", "first")}
	diffs := NewDifferenceSet()

	changed := CompareSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0].Id":   "expected f, got s",
		"[0].Path": "expected first, got second",
		"[1].Id":   "expected s, got f",
		"[1].Path": "expected second, got first",
	}))
}

func TestCompareSlices_WhenOtherHasAdditionalItems_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}
	diffs := NewDifferenceSet()

	changed := CompareSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestCompareSlices_WhenOtherHasFewerItems_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first")}
	diffs := NewDifferenceSet()

	changed := CompareSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestCompareSlices_WhenSelfIsNil_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	diffs := NewDifferenceSet()

	changed := CompareSlices(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestCompareSlices_WhenOtherIsNil_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	diffs := NewDifferenceSet()

	changed := CompareSlices(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<missing>",
		"[1]": "<missing>",
	}))
}

func TestCompareSlicesByKey_WhenSlicesAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string][]*FakeDiffable{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
					return ref.Id
				}, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareSlicesByKey_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	diffs := NewDifferenceSet()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestCompareSlicesByKey_WhenItemsAreReordered_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path"), NewFakeDiffable("first", "first-path")}
	diffs := NewDifferenceSet()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestCompareSlicesByKey_WhenMatchingItemsDiffer_ShouldRecordDifferencesForTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "changed-second-path"), NewFakeDiffable("first", "changed-first-path")}
	diffs := NewDifferenceSet()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first].Path":  "expected first-path, got changed-first-path",
		"[second].Path": "expected second-path, got changed-second-path",
	}))
}

func TestCompareSlicesByKey_WhenOtherHasAdditionalItems_ShouldRecordAllExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path"), NewFakeDiffable("first", "first-path"), NewFakeDiffable("third", "third-path")}
	diffs := NewDifferenceSet()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<extra>",
		"[third]":  "<extra>",
	}))
}

func TestCompareSlicesByKey_WhenOtherHasFewerItems_ShouldRecordAllMissingKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path"), NewFakeDiffable("third", "third-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path")}
	diffs := NewDifferenceSet()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]": "<missing>",
		"[third]": "<missing>",
	}))
}

func TestCompareSlicesByKey_WhenSelfIsNil_ShouldRecordAllExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	diffs := NewDifferenceSet()

	changed := CompareSlicesByKey(nil, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestCompareSlicesByKey_WhenOtherIsNil_ShouldRecordAllMissingKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	diffs := NewDifferenceSet()

	changed := CompareSlicesByKey(self, nil, func(ref *FakeDiffable) string {
		return ref.Id
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}

func TestCompareStringSlices_WhenSlicesAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string][]string{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := CompareStringSlices(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareStringSlices_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"", "first", "second"}
	other := []string{"", "first", "second"}
	diffs := NewDifferenceSet()

	changed := CompareStringSlices(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestCompareStringSlices_WhenItemsDiffer_ShouldRecordDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "", "third"}
	other := []string{"first", "changed-second", "changed-third"}
	diffs := NewDifferenceSet()

	changed := CompareStringSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": `expected "", got "changed-second"`,
		"[2]": `expected "third", got "changed-third"`,
	}))
}

func TestCompareStringSlices_WhenItemsAreReordered_ShouldRecordDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "second"}
	other := []string{"second", "first"}
	diffs := NewDifferenceSet()

	changed := CompareStringSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": `expected "first", got "second"`,
		"[1]": `expected "second", got "first"`,
	}))
}

func TestCompareStringSlices_WhenOtherHasAdditionalItems_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first"}
	other := []string{"first", "", "third"}
	diffs := NewDifferenceSet()

	changed := CompareStringSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestCompareStringSlices_WhenOtherHasFewerItems_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "", "third"}
	other := []string{"first"}
	diffs := NewDifferenceSet()

	changed := CompareStringSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestCompareStringSlices_WhenSelfIsNil_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []string{"first", "second"}
	diffs := NewDifferenceSet()

	changed := CompareStringSlices(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestCompareStringSlices_WhenOtherIsNil_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "second"}
	diffs := NewDifferenceSet()

	changed := CompareStringSlices(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<missing>",
		"[1]": "<missing>",
	}))
}

func TestCompareIntSlices_WhenSlicesAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string][]int{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := CompareIntSlices(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareIntSlices_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{-1, 0, 1}
	other := []int{-1, 0, 1}
	diffs := NewDifferenceSet()

	changed := CompareIntSlices(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestCompareIntSlices_WhenItemsDiffer_ShouldRecordDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{1, 0, -3}
	other := []int{1, 2, 3}
	diffs := NewDifferenceSet()

	changed := CompareIntSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "expected 0, got 2",
		"[2]": "expected -3, got 3",
	}))
}

func TestCompareIntSlices_WhenItemsAreReordered_ShouldRecordDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{1, 2}
	other := []int{2, 1}
	diffs := NewDifferenceSet()

	changed := CompareIntSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "expected 1, got 2",
		"[1]": "expected 2, got 1",
	}))
}

func TestCompareIntSlices_WhenOtherHasAdditionalItems_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{1}
	other := []int{1, 0, -3}
	diffs := NewDifferenceSet()

	changed := CompareIntSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestCompareIntSlices_WhenOtherHasFewerItems_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{1, 0, -3}
	other := []int{1}
	diffs := NewDifferenceSet()

	changed := CompareIntSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestCompareIntSlices_WhenSelfIsNil_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []int{1, 2}
	diffs := NewDifferenceSet()

	changed := CompareIntSlices(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestCompareIntSlices_WhenOtherIsNil_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{1, 2}
	diffs := NewDifferenceSet()

	changed := CompareIntSlices(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<missing>",
		"[1]": "<missing>",
	}))
}
