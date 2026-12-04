/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestDiffMap_WhenBothMapsAreEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()

	cases := map[string]map[string]*KubernetesOwnerReference{
		"nil":   nil,
		"empty": {},
	}

	for selfName, self := range cases {
		for otherName, other := range cases {
			t.Run(selfName+"_"+otherName, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				diffs := NewDifferenceSet()

				changed := DiffMap(self, other, diffs)

				g.Expect(changed).To(BeFalse())
				g.Expect(diffs.differences).To(BeEmpty())
			})
		}
	}
}

func TestDiffMap_WhenItemsAreEqual_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*KubernetesOwnerReference{
		"first":  {Name: "first"},
		"second": {Name: "second"},
	}
	other := map[string]*KubernetesOwnerReference{
		"first":  {Name: "first"},
		"second": {Name: "second"},
	}
	diffs := NewDifferenceSet()

	changed := DiffMap(self, other, diffs)

	g.Expect(changed).To(BeFalse())
	g.Expect(diffs.differences).To(BeEmpty())
}

func TestDiffMap_WhenMatchingItemsDiffer_ShouldRecordDifferenceAtTheirKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*KubernetesOwnerReference{
		"first": {Name: "before"},
	}
	other := map[string]*KubernetesOwnerReference{
		"first": {Name: "after"},
	}
	diffs := NewDifferenceSet()

	changed := DiffMap(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first].name": `expected "before", got "after"`,
	}))
}

func TestDiffMap_WhenOtherIsMissingKeys_ShouldRecordEachMissingKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*KubernetesOwnerReference{
		"first":  {Name: "first"},
		"second": {Name: "second"},
	}
	other := map[string]*KubernetesOwnerReference{
		"first": {Name: "first"},
	}
	diffs := NewDifferenceSet()

	changed := DiffMap(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<missing>",
	}))
}

func TestDiffMap_WhenOtherHasAdditionalKeys_ShouldRecordEachExtraKey(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*KubernetesOwnerReference{
		"first": {Name: "first"},
	}
	other := map[string]*KubernetesOwnerReference{
		"first":  {Name: "first"},
		"second": {Name: "second"},
	}
	diffs := NewDifferenceSet()

	changed := DiffMap(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[second]": "<extra>",
	}))
}

func TestDiffMap_WhenMapsHaveDifferentKeys_ShouldRecordMissingAndExtraKeys(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*KubernetesOwnerReference{
		"self-only": {Name: "self"},
	}
	other := map[string]*KubernetesOwnerReference{
		"other-only": {Name: "other"},
	}
	diffs := NewDifferenceSet()

	changed := DiffMap(self, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[other-only]": "<extra>",
		"[self-only]":  "<missing>",
	}))
}

func TestDiffMap_WhenSelfIsNil_ShouldRecordAllOtherKeysAsExtra(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	other := map[string]*KubernetesOwnerReference{
		"first":  {Name: "first"},
		"second": {Name: "second"},
	}
	diffs := NewDifferenceSet()

	changed := DiffMap(nil, other, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<extra>",
		"[second]": "<extra>",
	}))
}

func TestDiffMap_WhenOtherIsNil_ShouldRecordAllSelfKeysAsMissing(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*KubernetesOwnerReference{
		"first":  {Name: "first"},
		"second": {Name: "second"},
	}
	diffs := NewDifferenceSet()

	changed := DiffMap(self, nil, diffs)

	g.Expect(changed).To(BeTrue())
	g.Expect(diffs.differences).To(Equal(map[string]string{
		"[first]":  "<missing>",
		"[second]": "<missing>",
	}))
}
