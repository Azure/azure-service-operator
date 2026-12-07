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
				result := NewResult()

				changed := CompareSlices(self, other, result)

				g.Expect(changed).To(BeFalse())
				g.Expect(result.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareSlices_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	result := NewResult()

	changed := CompareSlices(self, other, result)

	g.Expect(changed).To(BeFalse())
	g.Expect(result.differences).To(BeEmpty())
}

func TestCompareSlices_WhenItemsDiffer_ShouldRecordDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "changed-second"), NewFakeDiffable("t", "changed-third")}
	result := NewResult()

	changed := CompareSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[1].Path": "expected second, got changed-second",
		"[2].Path": "expected third, got changed-third",
	}))
}

func TestCompareSlices_WhenItemsAreReordered_ShouldRecordDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	other := []*FakeDiffable{NewFakeDiffable("s", "second"), NewFakeDiffable("f", "first")}
	result := NewResult()

	changed := CompareSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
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

	result := NewResult()
	changed := CompareSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestCompareSlices_WhenOtherHasFewerItems_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first")}

	result := NewResult()
	changed := CompareSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestCompareSlices_WhenSelfIsNil_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}

	result := NewResult()
	changed := CompareSlices(nil, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestCompareSlices_WhenOtherIsNil_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}

	result := NewResult()
	changed := CompareSlices(self, nil, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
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

				result := NewResult()
				changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
					return ref.Id
				}, result)

				g.Expect(changed).To(BeFalse())
				g.Expect(result.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareSlicesByKey_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	result := NewResult()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(changed).To(BeFalse())
	g.Expect(result.differences).To(BeEmpty())
}

func TestCompareSlicesByKey_WhenItemsAreReordered_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path"), NewFakeDiffable("first", "first-path")}
	result := NewResult()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(changed).To(BeFalse())
	g.Expect(result.differences).To(BeEmpty())
}

func TestCompareSlicesByKey_WhenKeysAreRepeated_ShouldCompareEachOccurrence(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		self     []*FakeDiffable
		other    []*FakeDiffable
		expected map[string]string
	}{
		"matching occurrences retain their relative order": {
			self:  []*FakeDiffable{NewFakeDiffable("x", "before"), NewFakeDiffable("x", "same")},
			other: []*FakeDiffable{NewFakeDiffable("x", "after"), NewFakeDiffable("x", "same")},
			expected: map[string]string{
				"[x].Path": "expected before, got after",
			},
		},
		"unmatched self occurrence is missing": {
			self:     []*FakeDiffable{NewFakeDiffable("x", "same"), NewFakeDiffable("x", "same")},
			other:    []*FakeDiffable{NewFakeDiffable("x", "same")},
			expected: map[string]string{"[x]": "<missing>"},
		},
		"unmatched other occurrence is extra": {
			self:     []*FakeDiffable{NewFakeDiffable("x", "same")},
			other:    []*FakeDiffable{NewFakeDiffable("x", "same"), NewFakeDiffable("x", "same")},
			expected: map[string]string{"[x]": "<extra>"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			result := NewResult()

			changed := CompareSlicesByKey(tc.self, tc.other, func(ref *FakeDiffable) string {
				return ref.Id
			}, result)

			g.Expect(changed).To(BeTrue())
			g.Expect(result.differences).To(Equal(tc.expected))
		})
	}
}

func TestCompareSlicesByKey_WhenSorting_ShouldNotModifyInputs(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	first := NewFakeDiffable("first", "first-path")
	second := NewFakeDiffable("second", "second-path")
	third := NewFakeDiffable("third", "third-path")
	self := []*FakeDiffable{third, first, second}
	other := []*FakeDiffable{second, third, first}

	CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, NewResult())

	g.Expect(self).To(Equal([]*FakeDiffable{third, first, second}))
	g.Expect(other).To(Equal([]*FakeDiffable{second, third, first}))
}

func TestCompareSlicesByKey_WhenKeysAreInterleaved_ShouldAlignMatchingItems(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("e", "same"), NewFakeDiffable("a", "same"), NewFakeDiffable("c", "before")}
	other := []*FakeDiffable{NewFakeDiffable("d", "same"), NewFakeDiffable("c", "after"), NewFakeDiffable("b", "same")}
	result := NewResult()

	CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(result.differences).To(Equal(map[string]string{
		"[a]":      "<missing>",
		"[b]":      "<extra>",
		"[c].Path": "expected before, got after",
		"[d]":      "<extra>",
		"[e]":      "<missing>",
	}))
}

func TestCompareSlicesByKey_WhenMatchingItemsDiffer_ShouldRecordDifferencesForTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "changed-second-path"), NewFakeDiffable("first", "changed-first-path")}
	result := NewResult()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[first].Path":  "expected first-path, got changed-first-path",
		"[second].Path": "expected second-path, got changed-second-path",
	}))
}

func TestCompareSlicesByKey_WhenOtherHasAdditionalItems_ShouldRecordAllExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path"), NewFakeDiffable("first", "first-path"), NewFakeDiffable("third", "third-path")}
	result := NewResult()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[second]": "<extra>",
		"[third]":  "<extra>",
	}))
}

func TestCompareSlicesByKey_WhenOtherHasFewerItems_ShouldRecordAllMissingKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path"), NewFakeDiffable("third", "third-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path")}
	result := NewResult()

	changed := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[first]": "<missing>",
		"[third]": "<missing>",
	}))
}

func TestCompareSlicesByKey_WhenSelfIsNil_ShouldRecordAllExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	result := NewResult()

	changed := CompareSlicesByKey(nil, other, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestCompareSlicesByKey_WhenOtherIsNil_ShouldRecordAllMissingKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	result := NewResult()

	changed := CompareSlicesByKey(self, nil, func(ref *FakeDiffable) string {
		return ref.Id
	}, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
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
				result := NewResult()

				changed := CompareStringSlices(self, other, result)

				g.Expect(changed).To(BeFalse())
				g.Expect(result.differences).To(BeEmpty())
			})
		}
	}
}

func TestCompareStringSlices_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"", "first", "second"}
	other := []string{"", "first", "second"}
	result := NewResult()

	changed := CompareStringSlices(self, other, result)

	g.Expect(changed).To(BeFalse())
	g.Expect(result.differences).To(BeEmpty())
}

func TestCompareStringSlices_WhenItemsDiffer_ShouldRecordDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "", "third"}
	other := []string{"first", "changed-second", "changed-third"}
	result := NewResult()

	changed := CompareStringSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[1]": `expected "", got "changed-second"`,
		"[2]": `expected "third", got "changed-third"`,
	}))
}

func TestCompareStringSlices_WhenItemsAreReordered_ShouldRecordDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "second"}
	other := []string{"second", "first"}
	result := NewResult()

	changed := CompareStringSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[0]": `expected "first", got "second"`,
		"[1]": `expected "second", got "first"`,
	}))
}

func TestCompareStringSlices_WhenOtherHasAdditionalItems_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first"}
	other := []string{"first", "", "third"}
	result := NewResult()

	changed := CompareStringSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestCompareStringSlices_WhenOtherHasFewerItems_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "", "third"}
	other := []string{"first"}
	result := NewResult()

	changed := CompareStringSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestCompareStringSlices_WhenSelfIsNil_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []string{"first", "second"}
	result := NewResult()

	changed := CompareStringSlices(nil, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestCompareStringSlices_WhenOtherIsNil_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "second"}
	result := NewResult()

	changed := CompareStringSlices(self, nil, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[0]": "<missing>",
		"[1]": "<missing>",
	}))
}

func TestCompareIntSlices_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{-1, 0, 1}
	other := []int{-1, 0, 1}
	result := NewResult()

	changed := CompareIntSlices(self, other, result)

	g.Expect(changed).To(BeFalse())
	g.Expect(result.differences).To(BeEmpty())
}

func TestCompareIntSlices_WhenItemsDiffer_ShouldRecordDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{1, 0, -3}
	other := []int{1, 2, 3}
	result := NewResult()

	changed := CompareIntSlices(self, other, result)

	g.Expect(changed).To(BeTrue())
	g.Expect(result.differences).To(Equal(map[string]string{
		"[1]": "expected 0, got 2",
		"[2]": "expected -3, got 3",
	}))
}
