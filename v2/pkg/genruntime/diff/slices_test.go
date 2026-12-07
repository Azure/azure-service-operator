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

func TestCompareSlices_WhenBothSlicesAreEmpty_ShouldReturnNil(t *testing.T) {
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
				result := CompareSlices(self, other)

				g.Expect(result).To(BeNil())
			})
		}
	}
}

func TestCompareSlices_WhenItemsAreEqual_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	result := CompareSlices(self, other)

	g.Expect(result).To(BeNil())
}

func TestCompareSlices_WhenItemsDiffer_ShouldReportPropertyDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "changed-second"), NewFakeDiffable("t", "changed-third")}
	result := CompareSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[1].Path": "expected second, got changed-second",
		"[2].Path": "expected third, got changed-third",
	}))
}

func TestCompareSlices_WhenItemsAreReordered_ShouldReportPropertyDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}
	other := []*FakeDiffable{NewFakeDiffable("s", "second"), NewFakeDiffable("f", "first")}
	result := CompareSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[0].Id":   "expected f, got s",
		"[0].Path": "expected first, got second",
		"[1].Id":   "expected s, got f",
		"[1].Path": "expected second, got first",
	}))
}

func TestCompareSlices_WhenOtherHasAdditionalItems_ShouldReportAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}

	result := CompareSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestCompareSlices_WhenOtherHasFewerItems_ShouldReportAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second"), NewFakeDiffable("t", "third")}
	other := []*FakeDiffable{NewFakeDiffable("f", "first")}

	result := CompareSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestCompareSlices_WhenSelfIsNil_ShouldReportAllOtherIndicesAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}

	result := CompareSlices(nil, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestCompareSlices_WhenOtherIsNil_ShouldReportAllSelfIndicesAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("f", "first"), NewFakeDiffable("s", "second")}

	result := CompareSlices(self, nil)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[0]": "<missing>",
		"[1]": "<missing>",
	}))
}

func TestCompareSlicesByKey_WhenBothSlicesAreEmpty_ShouldReturnNil(t *testing.T) {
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

				result := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
					return ref.Id
				})

				g.Expect(result).To(BeNil())
			})
		}
	}
}

func TestCompareSlicesByKey_WhenItemsAreEqual_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	result := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).To(BeNil())
}

func TestCompareSlicesByKey_WhenItemsAreReordered_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path"), NewFakeDiffable("first", "first-path")}
	result := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).To(BeNil())
}

func TestCompareSlicesByKey_WhenKeysAreRepeated_ShouldPairOccurrencesInOriginalOrder(t *testing.T) {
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
			result := CompareSlicesByKey(tc.self, tc.other, func(ref *FakeDiffable) string {
				return ref.Id
			})

			g.Expect(result).NotTo(BeNil())
			g.Expect(maps.Collect(result.All())).To(Equal(tc.expected))
		})
	}
}

func TestCompareSlicesByKey_WhenSorting_ShouldPreserveInputOrder(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	first := NewFakeDiffable("first", "first-path")
	second := NewFakeDiffable("second", "second-path")
	third := NewFakeDiffable("third", "third-path")
	self := []*FakeDiffable{third, first, second}
	other := []*FakeDiffable{second, third, first}

	CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(self).To(Equal([]*FakeDiffable{third, first, second}))
	g.Expect(other).To(Equal([]*FakeDiffable{second, third, first}))
}

func TestCompareSlicesByKey_WhenKeysAreInterleaved_ShouldReportDifferencesByKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("e", "same"), NewFakeDiffable("a", "same"), NewFakeDiffable("c", "before")}
	other := []*FakeDiffable{NewFakeDiffable("d", "same"), NewFakeDiffable("c", "after"), NewFakeDiffable("b", "same")}
	result := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[a]":      "<missing>",
		"[b]":      "<extra>",
		"[c].Path": "expected before, got after",
		"[d]":      "<extra>",
		"[e]":      "<missing>",
	}))
}

func TestCompareSlicesByKey_WhenMatchingItemsDiffer_ShouldReportPropertyDifferencesAtTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "changed-second-path"), NewFakeDiffable("first", "changed-first-path")}
	result := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first].Path":  "expected first-path, got changed-first-path",
		"[second].Path": "expected second-path, got changed-second-path",
	}))
}

func TestCompareSlicesByKey_WhenOtherHasAdditionalItems_ShouldReportAllExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path"), NewFakeDiffable("first", "first-path"), NewFakeDiffable("third", "third-path")}
	result := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[second]": "<extra>",
		"[third]":  "<extra>",
	}))
}

func TestCompareSlicesByKey_WhenOtherHasFewerItems_ShouldReportAllMissingKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path"), NewFakeDiffable("third", "third-path")}
	other := []*FakeDiffable{NewFakeDiffable("second", "second-path")}
	result := CompareSlicesByKey(self, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]": "<missing>",
		"[third]": "<missing>",
	}))
}

func TestCompareSlicesByKey_WhenSelfIsNil_ShouldReportAllOtherKeysAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	result := CompareSlicesByKey(nil, other, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestCompareSlicesByKey_WhenOtherIsNil_ShouldReportAllSelfKeysAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*FakeDiffable{NewFakeDiffable("first", "first-path"), NewFakeDiffable("second", "second-path")}
	result := CompareSlicesByKey(self, nil, func(ref *FakeDiffable) string {
		return ref.Id
	})

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}

func TestCompareStringSlices_WhenBothSlicesAreEmpty_ShouldReturnNil(t *testing.T) {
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
				result := CompareStringSlices(self, other)

				g.Expect(result).To(BeNil())
			})
		}
	}
}

func TestCompareStringSlices_WhenItemsAreEqual_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"", "first", "second"}
	other := []string{"", "first", "second"}
	result := CompareStringSlices(self, other)

	g.Expect(result).To(BeNil())
}

func TestCompareStringSlices_WhenItemsDiffer_ShouldReportDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "", "third"}
	other := []string{"first", "changed-second", "changed-third"}
	result := CompareStringSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[1]": `expected "", got "changed-second"`,
		"[2]": `expected "third", got "changed-third"`,
	}))
}

func TestCompareStringSlices_WhenItemsAreReordered_ShouldReportDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "second"}
	other := []string{"second", "first"}
	result := CompareStringSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[0]": `expected "first", got "second"`,
		"[1]": `expected "second", got "first"`,
	}))
}

func TestCompareStringSlices_WhenOtherHasAdditionalItems_ShouldReportAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first"}
	other := []string{"first", "", "third"}
	result := CompareStringSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestCompareStringSlices_WhenOtherHasFewerItems_ShouldReportAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "", "third"}
	other := []string{"first"}
	result := CompareStringSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestCompareStringSlices_WhenSelfIsNil_ShouldReportAllOtherIndicesAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []string{"first", "second"}
	result := CompareStringSlices(nil, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestCompareStringSlices_WhenOtherIsNil_ShouldReportAllSelfIndicesAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []string{"first", "second"}
	result := CompareStringSlices(self, nil)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[0]": "<missing>",
		"[1]": "<missing>",
	}))
}

func TestCompareIntSlices_WhenItemsAreEqual_ShouldReturnNil(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{-1, 0, 1}
	other := []int{-1, 0, 1}
	result := CompareIntSlices(self, other)

	g.Expect(result).To(BeNil())
}

func TestCompareIntSlices_WhenItemsDiffer_ShouldReportDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []int{1, 0, -3}
	other := []int{1, 2, 3}
	result := CompareIntSlices(self, other)

	g.Expect(result).NotTo(BeNil())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"[1]": "expected 0, got 2",
		"[2]": "expected -3, got 3",
	}))
}
