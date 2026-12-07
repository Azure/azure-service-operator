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

func TestResult_WhenAddingDifferences_ShouldReportFormattedMessagesAtTheirScopes(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		add  func(*Result)
		path string
	}{
		"property": {
			add: func(result *Result) {
				result.AddPropertyf("Name", "expected %s, got %s", "before", "after")
			},
			path: "Name",
		},
		"key": {
			add: func(result *Result) {
				result.AddKeyf("region.zone", "expected %s, got %s", "before", "after")
			},
			path: "[region.zone]",
		},
		"index": {
			add: func(result *Result) {
				result.AddIndexf(12, "expected %s, got %s", "before", "after")
			},
			path: "[12]",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			var result Result

			tc.add(&result)

			g.Expect(result.Empty()).To(BeFalse())
			g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
				tc.path: "expected before, got after",
			}))
		})
	}
}

func TestResult_WhenAddingNilOrEmptyChildren_ShouldRemainEmpty(t *testing.T) {
	t.Parallel()

	scopes := map[string]func(*Result, *Result){
		"property": func(result *Result, child *Result) {
			result.AddPropertyDiff("Name", child)
		},
		"key": func(result *Result, child *Result) {
			result.AddKeyDiff("region", child)
		},
		"index": func(result *Result, child *Result) {
			result.AddIndexDiff(2, child)
		},
	}
	children := map[string]*Result{
		"nil":   nil,
		"empty": NewResult(),
	}

	for scope, add := range scopes {
		for name, child := range children {
			t.Run(scope+"_"+name, func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				result := NewResult()

				add(result, child)

				g.Expect(result.Empty()).To(BeTrue())
				g.Expect(maps.Collect(result.All())).To(BeEmpty())
			})
		}
	}
}

func TestResult_All_WhenChildrenAreNested_ShouldFlattenPropertyKeyAndIndexPaths(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	leaf := NewResult()
	leaf.AddPropertyf("Name", "changed property")
	leaf.AddKeyf("region.zone", "changed key")
	leaf.AddIndexf(12, "changed index")
	branch := NewResult()
	branch.AddPropertyDiff("Settings", leaf)
	branch.AddKeyDiff("resource", leaf)
	branch.AddIndexDiff(2, leaf)
	result := NewResult()
	result.AddPropertyDiff("Spec", branch)

	g.Expect(result.Empty()).To(BeFalse())
	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"Spec.Settings.Name":          "changed property",
		"Spec.Settings[region.zone]":  "changed key",
		"Spec.Settings[12]":           "changed index",
		"Spec[resource].Name":         "changed property",
		"Spec[resource][region.zone]": "changed key",
		"Spec[resource][12]":          "changed index",
		"Spec[2].Name":                "changed property",
		"Spec[2][region.zone]":        "changed key",
		"Spec[2][12]":                 "changed index",
	}))
}

func TestResult_All_WhenLocalAndNestedDifferencesExist_ShouldYieldLocalDifferencesFirst(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	child := NewResult()
	child.AddPropertyf("Name", "nested")
	result := NewResult()
	result.AddPropertyf("Location", "local location")
	result.AddPropertyf("Size", "local size")
	result.AddPropertyDiff("Spec", child)

	var paths []string
	for path := range result.All() {
		paths = append(paths, path)
	}

	g.Expect(paths).To(HaveLen(3))
	g.Expect(paths[:2]).To(ConsistOf("Location", "Size"))
	g.Expect(paths[2]).To(Equal("Spec.Name"))
}

func TestResult_All_WhenConsumerBreaks_ShouldStopYielding(t *testing.T) {
	t.Parallel()

	for _, nested := range []bool{false, true} {
		name := "local"
		if nested {
			name = "nested"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			child := NewResult()
			child.AddPropertyf("First", "first")
			child.AddPropertyf("Second", "second")
			result := NewResult()
			result.AddPropertyDiff("Spec", child)
			result.AddPropertyDiff("Status", child)
			if !nested {
				result.AddPropertyf("Location", "local location")
				result.AddPropertyf("Size", "local size")
			}

			visited := 0
			for range result.All() {
				visited++
				break
			}

			g.Expect(visited).To(Equal(1))
		})
	}
}

func TestResult_All_WhenCollectionsAreNested_ShouldReportNestedCollectionDifferences(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	self := map[string]*FakeDiffable{
		"first":   NewFakeDiffable("f", "before"),
		"missing": NewFakeDiffable("m", "missing"),
	}
	other := map[string]*FakeDiffable{
		"first": NewFakeDiffable("f", "after"),
		"extra": NewFakeDiffable("e", "extra"),
	}
	result := NewResult()
	result.AddPropertyDiff("Resources", CompareMapsOfDiffable(self, other))
	result.AddPropertyDiff("Names", CompareStringSlices([]string{"before"}, []string{"after", "extra"}))
	result.AddPropertyDiff("Unchanged", CompareIntSlices([]int{1}, []int{1}))

	g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
		"Resources[first].Path": "expected before, got after",
		"Resources[missing]":    "<missing>",
		"Resources[extra]":      "<extra>",
		"Names[0]":              `expected "before", got "after"`,
		"Names[1]":              "<extra>",
	}))
}
