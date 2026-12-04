/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestDiffOrderedSlices_WhenSlicesAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string][]*KubernetesOwnerReference{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := DiffOrderedSlices(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestDiffOrderedSlices_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}}
	other := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}}
	diffs := NewDifferenceSet()

	changed := DiffOrderedSlices(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestDiffOrderedSlices_WhenItemsDiffer_ShouldRecordDifferencesAtTheirIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}, {Name: "third"}}
	other := []*KubernetesOwnerReference{{Name: "first"}, {Name: "changed-second"}, {Name: "changed-third"}}
	diffs := NewDifferenceSet()

	changed := DiffOrderedSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1].name": `expected "second", got "changed-second"`,
		"[2].name": `expected "third", got "changed-third"`,
	}))
}

func TestDiffOrderedSlices_WhenItemsAreReordered_ShouldRecordDifferencesAtEachIndex(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}}
	other := []*KubernetesOwnerReference{{Name: "second"}, {Name: "first"}}
	diffs := NewDifferenceSet()

	changed := DiffOrderedSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0].name": `expected "first", got "second"`,
		"[1].name": `expected "second", got "first"`,
	}))
}

func TestDiffOrderedSlices_WhenOtherHasAdditionalItems_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KubernetesOwnerReference{{Name: "first"}}
	other := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}, {Name: "third"}}
	diffs := NewDifferenceSet()

	changed := DiffOrderedSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<extra>",
		"[2]": "<extra>",
	}))
}

func TestDiffOrderedSlices_WhenOtherHasFewerItems_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}, {Name: "third"}}
	other := []*KubernetesOwnerReference{{Name: "first"}}
	diffs := NewDifferenceSet()

	changed := DiffOrderedSlices(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[1]": "<missing>",
		"[2]": "<missing>",
	}))
}

func TestDiffOrderedSlices_WhenSelfIsNil_ShouldRecordAllExtraIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}}
	diffs := NewDifferenceSet()

	changed := DiffOrderedSlices(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<extra>",
		"[1]": "<extra>",
	}))
}

func TestDiffOrderedSlices_WhenOtherIsNil_ShouldRecordAllMissingIndices(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KubernetesOwnerReference{{Name: "first"}, {Name: "second"}}
	diffs := NewDifferenceSet()

	changed := DiffOrderedSlices(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[0]": "<missing>",
		"[1]": "<missing>",
	}))
}

func TestDiffSlicesWithKeyFunc_WhenSlicesAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string][]*KnownResourceReference{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := DiffSlicesWithKeyFunc(self, other, func(ref *KnownResourceReference) string {
					return ref.Name
				}, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestDiffSlicesWithKeyFunc_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KnownResourceReference{{Name: "first", ARMID: "first-id"}, {Name: "second", ARMID: "second-id"}}
	other := []*KnownResourceReference{{Name: "first", ARMID: "first-id"}, {Name: "second", ARMID: "second-id"}}
	diffs := NewDifferenceSet()

	changed := DiffSlicesWithKeyFunc(self, other, func(ref *KnownResourceReference) string {
		return ref.Name
	}, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestDiffSlicesWithKeyFunc_WhenItemsAreReordered_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KnownResourceReference{{Name: "first", ARMID: "first-id"}, {Name: "second", ARMID: "second-id"}}
	other := []*KnownResourceReference{{Name: "second", ARMID: "second-id"}, {Name: "first", ARMID: "first-id"}}
	diffs := NewDifferenceSet()

	changed := DiffSlicesWithKeyFunc(self, other, func(ref *KnownResourceReference) string {
		return ref.Name
	}, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestDiffSlicesWithKeyFunc_WhenMatchingItemsDiffer_ShouldRecordDifferencesForTheirKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KnownResourceReference{{Name: "first", ARMID: "first-id"}, {Name: "second", ARMID: "second-id"}}
	other := []*KnownResourceReference{{Name: "second", ARMID: "changed-second-id"}, {Name: "first", ARMID: "changed-first-id"}}
	diffs := NewDifferenceSet()

	changed := DiffSlicesWithKeyFunc(self, other, func(ref *KnownResourceReference) string {
		return ref.Name
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first].armId":  `expected "first-id", got "changed-first-id"`,
		"[second].armId": `expected "second-id", got "changed-second-id"`,
	}))
}

func TestDiffSlicesWithKeyFunc_WhenOtherHasAdditionalItems_ShouldRecordAllExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KnownResourceReference{{Name: "first"}}
	other := []*KnownResourceReference{{Name: "second"}, {Name: "first"}, {Name: "third"}}
	diffs := NewDifferenceSet()

	changed := DiffSlicesWithKeyFunc(self, other, func(ref *KnownResourceReference) string {
		return ref.Name
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<extra>",
		"[third]":  "<extra>",
	}))
}

func TestDiffSlicesWithKeyFunc_WhenOtherHasFewerItems_ShouldRecordAllMissingKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KnownResourceReference{{Name: "first"}, {Name: "second"}, {Name: "third"}}
	other := []*KnownResourceReference{{Name: "second"}}
	diffs := NewDifferenceSet()

	changed := DiffSlicesWithKeyFunc(self, other, func(ref *KnownResourceReference) string {
		return ref.Name
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]": "<missing>",
		"[third]": "<missing>",
	}))
}

func TestDiffSlicesWithKeyFunc_WhenSelfIsNil_ShouldRecordAllExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := []*KnownResourceReference{{Name: "first"}, {Name: "second"}}
	diffs := NewDifferenceSet()

	changed := DiffSlicesWithKeyFunc(nil, other, func(ref *KnownResourceReference) string {
		return ref.Name
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestDiffSlicesWithKeyFunc_WhenOtherIsNil_ShouldRecordAllMissingKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := []*KnownResourceReference{{Name: "first"}, {Name: "second"}}
	diffs := NewDifferenceSet()

	changed := DiffSlicesWithKeyFunc(self, nil, func(ref *KnownResourceReference) string {
		return ref.Name
	}, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}
