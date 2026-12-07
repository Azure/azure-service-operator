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

var (
	validARMIDRef                    = genruntime.ResourceReference{ARMID: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/microsoft.compute/VirtualMachine/myvm"}
	validKubRef                      = genruntime.ResourceReference{Group: "microsoft.resources.azure.com", Kind: "ResourceGroup", Name: "myrg"}
	invalidRefBothSpecified          = genruntime.ResourceReference{Group: "microsoft.resources.azure.com", Kind: "ResourceGroup", Name: "myrg", ARMID: "oops"}
	invalidRefNeitherSpecified       = genruntime.ResourceReference{}
	invalidRefIncompleteKubReference = genruntime.ResourceReference{Group: "microsoft.resources.azure.com", Name: "myrg"}
)

func Test_ResourceReference_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		ref          genruntime.ResourceReference
		errSubstring string
	}{
		{
			name:         "valid ARM reference is valid",
			ref:          validARMIDRef,
			errSubstring: "",
		},
		{
			name:         "valid Kubernetes reference is valid",
			ref:          validKubRef,
			errSubstring: "",
		},
		{
			name:         "both ARM and Kubernetes fields filled out, reference is invalid",
			ref:          invalidRefBothSpecified,
			errSubstring: "'ARMID' field is mutually exclusive with",
		},
		{
			name:         "nothing filled out, reference is invalid",
			ref:          invalidRefNeitherSpecified,
			errSubstring: "at least one of ['ARMID'] or ['Group', 'Kind', 'Namespace', 'Name'] must be set for ResourceReference",
		},
		{
			name:         "incomplete Kubernetes reference is invalid",
			ref:          invalidRefIncompleteKubReference,
			errSubstring: "'Group', 'Kind', 'Namespace', and 'Name' must all be specified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			_, err := tt.ref.Validate()
			if tt.errSubstring != "" {
				g.Expect(err).To(HaveOccurred())
				g.Expect(err.Error()).To(ContainSubstring(tt.errSubstring))
			} else {
				g.Expect(err).ToNot(HaveOccurred())
			}
		})
	}
}

func Test_ResourceReference_IsARMOrKubernetes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		ref          genruntime.ResourceReference
		isARM        bool
		isKubernetes bool
	}{
		{
			name:         "valid ARM reference is ARM",
			ref:          validARMIDRef,
			isARM:        true,
			isKubernetes: false,
		},
		{
			name:         "valid Kubernetes reference is Kubernetes",
			ref:          validKubRef,
			isARM:        false,
			isKubernetes: true,
		},
		{
			name:         "both ARM and Kubernetes fields filled out, reference is neither",
			ref:          invalidRefBothSpecified,
			isARM:        false,
			isKubernetes: false,
		},
		{
			name:         "nothing filled out, reference is neither",
			ref:          invalidRefNeitherSpecified,
			isARM:        false,
			isKubernetes: false,
		},
		{
			name:         "incomplete Kubernetes reference is neither",
			ref:          invalidRefIncompleteKubReference,
			isARM:        false,
			isKubernetes: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			g.Expect(tt.ref.IsDirectARMReference()).To(Equal(tt.isARM))
			g.Expect(tt.ref.IsKubernetesReference()).To(Equal(tt.isKubernetes))
		})
	}
}

func Test_ResourceReference_AsNamespacedReference_ARMReferenceHasNoNamespace(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	namespace := "default"

	namespacedRef := validARMIDRef.AsNamespacedRef(namespace)
	g.Expect(namespacedRef.Namespace).To(BeEmpty())
}

func Test_ResourceReference_AsNamespacedReference_KubernetesReferenceHasNamespace(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	namespace := "default"

	namespacedRef := validKubRef.AsNamespacedRef(namespace)
	g.Expect(namespacedRef.Namespace).To(Equal(namespace))
}

func Test_KnownResourceReference_DiffWith(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		self     genruntime.KnownResourceReference
		other    genruntime.KnownResourceReference
		expected map[string]string
	}{
		"empty references return nil": {},
		"equal Kubernetes references return nil": {
			self:  genruntime.KnownResourceReference{Name: "myrg"},
			other: genruntime.KnownResourceReference{Name: "myrg"},
		},
		"equal ARM references return nil": {
			self:  genruntime.KnownResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			other: genruntime.KnownResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
		},
		"ARM ID casing differences return nil": {
			self:  genruntime.KnownResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			other: genruntime.KnownResourceReference{ARMID: "/SUBSCRIPTIONS/SUB/RESOURCEGROUPS/RG"},
		},
		"name casing differences are reported": {
			self:     genruntime.KnownResourceReference{Name: "myrg"},
			other:    genruntime.KnownResourceReference{Name: "MYRG"},
			expected: map[string]string{"name": `expected "myrg", got "MYRG"`},
		},
		"different ARM IDs are reported": {
			self:  genruntime.KnownResourceReference{ARMID: "/subscriptions/sub/resourceGroups/before"},
			other: genruntime.KnownResourceReference{ARMID: "/subscriptions/sub/resourceGroups/after"},
			expected: map[string]string{
				"armId": `expected "/subscriptions/sub/resourceGroups/before", got "/subscriptions/sub/resourceGroups/after"`,
			},
		},
		"changing reference type reports all differences": {
			self:  genruntime.KnownResourceReference{Name: "myrg"},
			other: genruntime.KnownResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			expected: map[string]string{
				"name":  `expected "myrg", got ""`,
				"armId": `expected "", got "/subscriptions/sub/resourceGroups/rg"`,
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

func Test_KubernetesOwnerReference_DiffWith(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		self     genruntime.KubernetesOwnerReference
		other    genruntime.KubernetesOwnerReference
		expected map[string]string
	}{
		"empty references return nil": {},
		"equal references return nil": {
			self:  genruntime.KubernetesOwnerReference{Name: "myrg"},
			other: genruntime.KubernetesOwnerReference{Name: "myrg"},
		},
		"name casing differences are reported": {
			self:     genruntime.KubernetesOwnerReference{Name: "myrg"},
			other:    genruntime.KubernetesOwnerReference{Name: "MYRG"},
			expected: map[string]string{"name": `expected "myrg", got "MYRG"`},
		},
		"missing names are reported": {
			self:     genruntime.KubernetesOwnerReference{Name: "myrg"},
			expected: map[string]string{"name": `expected "myrg", got ""`},
		},
		"names with special characters are quoted": {
			self:     genruntime.KubernetesOwnerReference{Name: "before\"name"},
			other:    genruntime.KubernetesOwnerReference{Name: "after\nname"},
			expected: map[string]string{"name": `expected "before\"name", got "after\nname"`},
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

func Test_ArbitraryOwnerReference_DiffWith(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		self     genruntime.ArbitraryOwnerReference
		other    genruntime.ArbitraryOwnerReference
		expected map[string]string
	}{
		"empty references return nil": {},
		"equal Kubernetes references return nil": {
			self: genruntime.ArbitraryOwnerReference{
				Group: "microsoft.resources.azure.com", Kind: "ResourceGroup", Name: "myrg",
			},
			other: genruntime.ArbitraryOwnerReference{
				Group: "microsoft.resources.azure.com", Kind: "ResourceGroup", Name: "myrg",
			},
		},
		"equal ARM references return nil": {
			self:  genruntime.ArbitraryOwnerReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			other: genruntime.ArbitraryOwnerReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
		},
		"ARM ID casing differences return nil": {
			self:  genruntime.ArbitraryOwnerReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			other: genruntime.ArbitraryOwnerReference{ARMID: "/SUBSCRIPTIONS/SUB/RESOURCEGROUPS/RG"},
		},
		"name casing differences are reported": {
			self:     genruntime.ArbitraryOwnerReference{Name: "myrg"},
			other:    genruntime.ArbitraryOwnerReference{Name: "MYRG"},
			expected: map[string]string{"name": `expected "myrg", got "MYRG"`},
		},
		"group casing differences are reported": {
			self:     genruntime.ArbitraryOwnerReference{Group: "microsoft.resources.azure.com"},
			other:    genruntime.ArbitraryOwnerReference{Group: "MICROSOFT.RESOURCES.AZURE.COM"},
			expected: map[string]string{"group": `expected "microsoft.resources.azure.com", got "MICROSOFT.RESOURCES.AZURE.COM"`},
		},
		"kind casing differences are reported": {
			self:     genruntime.ArbitraryOwnerReference{Kind: "ResourceGroup"},
			other:    genruntime.ArbitraryOwnerReference{Kind: "resourcegroup"},
			expected: map[string]string{"kind": `expected "ResourceGroup", got "resourcegroup"`},
		},
		"different ARM IDs are reported": {
			self:  genruntime.ArbitraryOwnerReference{ARMID: "/subscriptions/sub/resourceGroups/before"},
			other: genruntime.ArbitraryOwnerReference{ARMID: "/subscriptions/sub/resourceGroups/after"},
			expected: map[string]string{
				"armId": `expected "/subscriptions/sub/resourceGroups/before", got "/subscriptions/sub/resourceGroups/after"`,
			},
		},
		"changing reference type reports all differences": {
			self: genruntime.ArbitraryOwnerReference{
				Group: "microsoft.resources.azure.com", Kind: "ResourceGroup", Name: "myrg",
			},
			other: genruntime.ArbitraryOwnerReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			expected: map[string]string{
				"name":  `expected "myrg", got ""`,
				"group": `expected "microsoft.resources.azure.com", got ""`,
				"kind":  `expected "ResourceGroup", got ""`,
				"armId": `expected "", got "/subscriptions/sub/resourceGroups/rg"`,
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

func Test_ResourceReference_DiffWith(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		self     genruntime.ResourceReference
		other    genruntime.ResourceReference
		expected map[string]string
	}{
		"empty references return nil": {},
		"equal Kubernetes references return nil": {
			self:  validKubRef,
			other: validKubRef,
		},
		"equal ARM references return nil": {
			self:  genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			other: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
		},
		"ARM ID casing differences return nil": {
			self:  genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			other: genruntime.ResourceReference{ARMID: "/SUBSCRIPTIONS/SUB/RESOURCEGROUPS/RG"},
		},
		"name casing differences are reported": {
			self:     genruntime.ResourceReference{Name: "myrg"},
			other:    genruntime.ResourceReference{Name: "MYRG"},
			expected: map[string]string{"name": `expected "myrg", got "MYRG"`},
		},
		"group casing differences are reported": {
			self:     genruntime.ResourceReference{Group: "microsoft.resources.azure.com"},
			other:    genruntime.ResourceReference{Group: "MICROSOFT.RESOURCES.AZURE.COM"},
			expected: map[string]string{"group": `expected "microsoft.resources.azure.com", got "MICROSOFT.RESOURCES.AZURE.COM"`},
		},
		"kind casing differences are reported": {
			self:     genruntime.ResourceReference{Kind: "ResourceGroup"},
			other:    genruntime.ResourceReference{Kind: "resourcegroup"},
			expected: map[string]string{"kind": `expected "ResourceGroup", got "resourcegroup"`},
		},
		"different ARM IDs are reported": {
			self:  genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/before"},
			other: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/after"},
			expected: map[string]string{
				"armId": `expected "/subscriptions/sub/resourceGroups/before", got "/subscriptions/sub/resourceGroups/after"`,
			},
		},
		"changing reference type reports all differences": {
			self:  validKubRef,
			other: genruntime.ResourceReference{ARMID: "/subscriptions/sub/resourceGroups/rg"},
			expected: map[string]string{
				"name":  `expected "myrg", got ""`,
				"group": `expected "microsoft.resources.azure.com", got ""`,
				"kind":  `expected "ResourceGroup", got ""`,
				"armId": `expected "", got "/subscriptions/sub/resourceGroups/rg"`,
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
