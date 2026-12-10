/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package genruntime

import (
	"strings"

	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/diff"
)

// WellKnownResourceReference is a variation of ResourceReference that also permits the referenced resource to be
// identified by a well known name.
type WellKnownResourceReference struct {
	ResourceReference `json:",inline"`

	WellKnownName string `json:"wellKnownName,omitempty"`
}

// Copy makes an independent copy of the WellKnownResourceReference
func (ref *WellKnownResourceReference) Copy() WellKnownResourceReference {
	return *ref
}

// CreateWellKnownResourceReferenceFromARMID creates a new WellKnownResourceReference from a string representing an ARM ID
func CreateWellKnownResourceReferenceFromARMID(armID string) WellKnownResourceReference {
	return WellKnownResourceReference{
		ResourceReference: ResourceReference{
			ARMID: armID,
		},
	}
}

var _ diff.Diffable[*WellKnownResourceReference] = &WellKnownResourceReference{}

func (ref *WellKnownResourceReference) DiffWith(other *WellKnownResourceReference) *diff.Result {
	result := diff.NewResult()

	// armId (case-insensitive)
	if !strings.EqualFold(ref.ARMID, other.ARMID) {
		result.AddPropertyf("armId", "expected %q, got %q", ref.ARMID, other.ARMID)
	}

	// group
	if ref.Group != other.Group {
		result.AddPropertyf("group", "expected %q, got %q", ref.Group, other.Group)
	}

	// kind
	if ref.Kind != other.Kind {
		result.AddPropertyf("kind", "expected %q, got %q", ref.Kind, other.Kind)
	}

	// name
	if ref.Name != other.Name {
		result.AddPropertyf("name", "expected %q, got %q", ref.Name, other.Name)
	}

	// wellKnownName
	if ref.WellKnownName != other.WellKnownName {
		result.AddPropertyf("wellKnownName", "expected %q, got %q", ref.WellKnownName, other.WellKnownName)
	}

	if result.Empty() {
		return nil
	}

	return result
}
