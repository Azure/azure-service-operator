/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package diff

import (
	"bytes"

	v1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/conditions"
)

// Compare two conditions
func CompareConditions(self conditions.Condition, other conditions.Condition) *Result {
	result := NewResult()

	// Type
	if self.Type != other.Type {
		result.AddPropertyf("type", "expected %s but got %s", self.Type, other.Type)
	}

	// Status
	if self.Status != other.Status {
		result.AddPropertyf("status", "expected %s but got %s", self.Status, other.Status)
	}

	// Severity
	if self.Severity != other.Severity {
		result.AddPropertyf("severity", "expected %s but got %s", self.Severity, other.Severity)
	}

	// LastTransitionTime
	if self.LastTransitionTime != other.LastTransitionTime {
		result.AddPropertyf("lastTransitionTime", "expected %s but got %s", self.LastTransitionTime, other.LastTransitionTime)
	}

	// ObservedGeneration
	if self.ObservedGeneration != other.ObservedGeneration {
		result.AddPropertyf("observedGeneration", "expected %d but got %d", self.ObservedGeneration, other.ObservedGeneration)
	}

	// Reason
	if self.Reason != other.Reason {
		result.AddPropertyf("reason", "expected %s but got %s", self.Reason, other.Reason)
	}

	// Message
	if self.Message != other.Message {
		result.AddPropertyf("message", "expected %s but got %s", self.Message, other.Message)
	}

	return result
}

// CompareJSON compares raw JSON bytes and returns nil if there are no differences.
func CompareJSON(self v1.JSON, other v1.JSON) *Result {
	if bytes.Equal(self.Raw, other.Raw) {
		return nil
	}

	result := NewResult()
	result.AddPropertyf("json", "expected %s but got %s", self.Raw, other.Raw)

	return result
}
