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

func TestDifferenceSet_WhenNotEmpty_ShouldBeChanged(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.Add("property", "self", "other")
	g.Expect(d.Changed()).To(BeTrue())
}

func TestDifferenceSet_WhenDifferenceAdded_ShouldBeRecorded(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	d.Add("property", "self", "other")

	diff, ok := d["property"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff.Self).To(Equal("self"))
	g.Expect(diff.Other).To(Equal("other"))
}

func TestDifferenceSetForProperty_WhenAdded_ShouldBeRecorded(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	dp := d.ForProperty("nested")

	dp.Add("property", "self", "other")

	diff, ok := d["nested.property"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff.Self).To(Equal("self"))
	g.Expect(diff.Other).To(Equal("other"))
}

func TestDifferenceSetForIndex_WhenAdded_ShouldBeRecorded(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	d := NewDifferenceSet()
	di := d.ForIndex("3")

	di.Add("property", "self", "other")

	diff, ok := d["[3].property"]
	g.Expect(ok).To(BeTrue())
	g.Expect(diff.Self).To(Equal("self"))
	g.Expect(diff.Other).To(Equal("other"))
}
