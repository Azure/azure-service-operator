/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestDifferenceSet_WhenEmpty_ShouldNotBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	g.Expect(d.Changed()).To(BeFalse())
}

func TestDifferenceSet_AfterPropertyDifferenceAdded_ShouldBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.AddPropertyf("property", "self: %s, other: %s", "this", "that")

	g.Expect(d.Changed()).To(BeTrue())
}

func TestDifferenceSet_AfterPropertyDifferenceAdded_ShouldContainDifference(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.AddPropertyf("property", "self: %s, other: %s", "this", "that")

	diff, ok := d.differences["property"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff).To(ContainSubstring("self"))
	g.Expect(diff).To(ContainSubstring("other"))
	g.Expect(diff).To(ContainSubstring("this"))
	g.Expect(diff).To(ContainSubstring("that"))
}

func TestDifferenceSet_AfterKeyDifferenceAdded_ShouldBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.AddKeyf("key", "self: %s, other: %s", "this", "that")

	g.Expect(d.Changed()).To(BeTrue())
}

func TestDifferenceSet_AfterKeyDifferenceAdded_ShouldContainDifference(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.AddKeyf("key", "self: %s, other: %s", "this", "that")

	diff, ok := d.differences["[key]"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff).To(ContainSubstring("self"))
	g.Expect(diff).To(ContainSubstring("other"))
	g.Expect(diff).To(ContainSubstring("this"))
	g.Expect(diff).To(ContainSubstring("that"))
}

func TestDifferenceSet_AfterIndexDifferenceAdded_ShouldBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.AddIndexf(3, "self: %s, other: %s", "this", "that")

	g.Expect(d.Changed()).To(BeTrue())
}

func TestDifferenceSet_AfterIndexDifferenceAdded_ShouldContainDifference(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.AddIndexf(3, "self: %s, other: %s", "this", "that")

	diff, ok := d.differences["[3]"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff).To(ContainSubstring("self"))
	g.Expect(diff).To(ContainSubstring("other"))
	g.Expect(diff).To(ContainSubstring("this"))
	g.Expect(diff).To(ContainSubstring("that"))
}

func TestDifferenceSet_ForProperty_WhenPropertyDifferenceAdded_ShouldBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	dp := d.ForProperty("nested")

	dp.AddPropertyf("property", "self: %s, other: %s", "this", "that")

	g.Expect(dp.Changed()).To(BeTrue())
	g.Expect(d.Changed()).To(BeTrue())
}

func TestDifferenceSet_ForProperty_WhenPropertyDifferenceAdded_ShouldBeRecorded(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	dp := d.ForProperty("nested")

	dp.AddPropertyf("property", "self: %s, other: %s", "this", "that")

	diff, ok := d.differences["nested.property"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff).To(ContainSubstring("self"))
	g.Expect(diff).To(ContainSubstring("other"))
	g.Expect(diff).To(ContainSubstring("this"))
	g.Expect(diff).To(ContainSubstring("that"))
}

func TestDifferenceSet_ForProperty_WhenKeyDifferenceAdded_ShouldBeRecorded(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	dp := d.ForProperty("nested")

	dp.AddKeyf("key", "self: %s, other: %s", "this", "that")

	diff, ok := d.differences["nested[key]"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff).To(ContainSubstring("self"))
	g.Expect(diff).To(ContainSubstring("other"))
	g.Expect(diff).To(ContainSubstring("this"))
	g.Expect(diff).To(ContainSubstring("that"))
}

func TestDifferenceSet_ForProperty_WhenIndexDifferenceAdded_ShouldBeRecorded(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	dp := d.ForProperty("nested")

	dp.AddIndexf(3, "self: %s, other: %s", "this", "that")

	diff, ok := d.differences["nested[3]"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff).To(ContainSubstring("self"))
	g.Expect(diff).To(ContainSubstring("other"))
	g.Expect(diff).To(ContainSubstring("this"))
	g.Expect(diff).To(ContainSubstring("that"))
}
