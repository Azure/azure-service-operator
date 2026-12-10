/*
Copyright (c) Microsoft Corporation.
Licensed under the MIT license.
*/

package genruntime_test

import (
	"maps"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/Azure/azure-service-operator/v2/pkg/genruntime"
)

func Test_WellKnownResourceReference_DiffWith(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		self     genruntime.WellKnownResourceReference
		other    genruntime.WellKnownResourceReference
		expected map[string]string
	}{
		"empty references return nil": {},
		"equal Kubernetes references return nil": {
			self:  genruntime.WellKnownResourceReference{ResourceReference: validKubRef},
			other: genruntime.WellKnownResourceReference{ResourceReference: validKubRef},
		},
		"equal ARM references return nil": {
			self: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			},
			other: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			},
		},
		"equal well-known references return nil": {
			self:  genruntime.WellKnownResourceReference{WellKnownName: "default"},
			other: genruntime.WellKnownResourceReference{WellKnownName: "default"},
		},
		"ARM ID casing differences return nil": {
			self: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			},
			other: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{ARMID: "/SUBSCRIPTIONS/SUB/RESOURCEGROUPS/RG"},
			},
		},
		"name casing differences are reported": {
			self: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{Name: "myrg"},
			},
			other: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{Name: "MYRG"},
			},
			expected: map[string]string{"name": `expected "myrg", got "MYRG"`},
		},
		"group casing differences are reported": {
			self: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{Group: "microsoft.resources.azure.com"},
			},
			other: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{Group: "MICROSOFT.RESOURCES.AZURE.COM"},
			},
			expected: map[string]string{"group": `expected "microsoft.resources.azure.com", got "MICROSOFT.RESOURCES.AZURE.COM"`},
		},
		"kind casing differences are reported": {
			self: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{Kind: "ResourceGroup"},
			},
			other: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{Kind: "resourcegroup"},
			},
			expected: map[string]string{"kind": `expected "ResourceGroup", got "resourcegroup"`},
		},
		"well-known name casing differences are reported": {
			self:     genruntime.WellKnownResourceReference{WellKnownName: "default"},
			other:    genruntime.WellKnownResourceReference{WellKnownName: "DEFAULT"},
			expected: map[string]string{"wellKnownName": `expected "default", got "DEFAULT"`},
		},
		"different ARM IDs are reported": {
			self: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/before"},
			},
			other: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/after"},
			},
			expected: map[string]string{
				"armId": `expected "/subscriptions/sub/resourceGroups/before", got "/subscriptions/sub/resourceGroups/after"`,
			},
		},
		"missing well-known names are reported": {
			self:     genruntime.WellKnownResourceReference{WellKnownName: "default"},
			expected: map[string]string{"wellKnownName": `expected "default", got ""`},
		},
		"multiple differing fields are all reported": {
			self: genruntime.WellKnownResourceReference{
				ResourceReference: validKubRef,
				WellKnownName:     "before",
			},
			other: genruntime.WellKnownResourceReference{
				ResourceReference: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
				WellKnownName:     "after",
			},
			expected: map[string]string{
				"name":          `expected "myrg", got ""`,
				"group":         `expected "microsoft.resources.azure.com", got ""`,
				"kind":          `expected "ResourceGroup", got ""`,
				"armId":         `expected "", got "/subscriptions/sub/resourceGroups/rg"`,
				"wellKnownName": `expected "before", got "after"`,
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			result := tt.self.DiffWith(&tt.other)

			if tt.expected == nil {
				g.Expect(result).To(BeNil())
			} else {
				g.Expect(result).NotTo(BeNil())
				g.Expect(maps.Collect(result.All())).To(Equal(tt.expected))
			}
		})
	}
}
