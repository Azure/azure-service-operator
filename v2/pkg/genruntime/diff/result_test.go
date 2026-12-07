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

func TestResult_WhenAddingRepeatedDifferences_ShouldPreserveEveryOccurrence(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		add   func(*Result, string)
		scope string
	}{
		"property": {
			add: func(result *Result, message string) {
				result.AddPropertyf("Name", "%s", message)
			},
			scope: "Name",
		},
		"key": {
			add: func(result *Result, message string) {
				result.AddKeyf("resource", "%s", message)
			},
			scope: "[resource]",
		},
		"index": {
			add: func(result *Result, message string) {
				result.AddIndexf(2, "%s", message)
			},
			scope: "[2]",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			result := NewResult()

			tc.add(result, "first")
			tc.add(result, "second")
			tc.add(result, "third")

			g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
				tc.scope:        "first",
				tc.scope + "/1": "second",
				tc.scope + "/2": "third",
			}))
		})
	}
}

func TestResult_WhenAddingRepeatedChildren_ShouldPreserveEveryOccurrence(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		add   func(*Result, *Result)
		scope string
	}{
		"property": {
			add: func(result *Result, child *Result) {
				result.AddPropertyDiff("Spec", child)
			},
			scope: "Spec",
		},
		"key": {
			add: func(result *Result, child *Result) {
				result.AddKeyDiff("resource", child)
			},
			scope: "[resource]",
		},
		"index": {
			add: func(result *Result, child *Result) {
				result.AddIndexDiff(2, child)
			},
			scope: "[2]",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			result := NewResult()

			for _, message := range []string{"first", "second", "third"} {
				child := NewResult()
				child.AddPropertyf("Name", "%s", message)
				tc.add(result, child)
			}

			g.Expect(maps.Collect(result.All())).To(Equal(map[string]string{
				tc.scope + ".Name":   "first",
				tc.scope + "/1.Name": "second",
				tc.scope + "/2.Name": "third",
			}))
		})
	}
}

func TestResult_WhenScopesAreSharedWithChildren_ShouldSkipOccupiedSuffixes(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		addFirst  func(*Result, string)
		addSecond func(*Result, string)
		expected  map[string]string
	}{
		"difference before child": {
			addFirst: func(result *Result, scope string) {
				result.AddPropertyf(scope, "local")
			},
			addSecond: func(result *Result, scope string) {
				child := NewResult()
				child.AddPropertyf("Name", "nested")
				result.AddPropertyDiff(scope, child)
			},
			expected: map[string]string{
				"Spec":        "local",
				"Spec/1.Name": "nested",
				"Spec/2.Name": "nested",
				"Spec/3":      "local",
			},
		},
		"child before difference": {
			addFirst: func(result *Result, scope string) {
				child := NewResult()
				child.AddPropertyf("Name", "nested")
				result.AddPropertyDiff(scope, child)
			},
			addSecond: func(result *Result, scope string) {
				result.AddPropertyf(scope, "local")
			},
			expected: map[string]string{
				"Spec.Name":   "nested",
				"Spec/1":      "local",
				"Spec/2":      "local",
				"Spec/3.Name": "nested",
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			result := NewResult()

			tc.addFirst(result, "Spec")
			tc.addSecond(result, "Spec/1")
			tc.addSecond(result, "Spec")
			tc.addFirst(result, "Spec")

			g.Expect(maps.Collect(result.All())).To(Equal(tc.expected))
		})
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
