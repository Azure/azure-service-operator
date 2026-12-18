/*
Copyright (c) Microsoft Corporation.
Licensed under the MIT license.
*/

package controllers_test

import (
	. "github.com/onsi/gomega"

	aks "github.com/Azure/azure-service-operator/v2/api/containerservice/v20260501"
	aks20260801 "github.com/Azure/azure-service-operator/v2/api/containerservice/v20260801"
	"github.com/Azure/azure-service-operator/v2/internal/testcommon"
	"github.com/Azure/azure-service-operator/v2/internal/util/to"
)

func AKS_ManagedCluster_ManagedNamespace_20260801_CRUD(tc *testcommon.KubePerTestContext, cluster *aks.ManagedCluster) {
	namespace := &aks20260801.ManagedNamespace{
		ObjectMeta: tc.MakeObjectMetaWithName("managedns1"),
		Spec: aks20260801.ManagedNamespace_Spec{
			Owner:    testcommon.AsOwner(cluster),
			Location: tc.AzureRegion,
			Properties: &aks20260801.NamespaceProperties{
				AdoptionPolicy: to.Ptr(aks20260801.AdoptionPolicy_Never),
				DeletePolicy:   to.Ptr(aks20260801.DeletePolicy_Delete),
				DefaultResourceQuota: &aks20260801.ResourceQuota{
					CpuRequest:    new("500m"),
					CpuLimit:      new("1000m"),
					MemoryRequest: new("512Mi"),
					MemoryLimit:   new("1Gi"),
				},
				DefaultNetworkPolicy: &aks20260801.NetworkPolicies{
					Ingress: to.Ptr(aks20260801.NetworkPolicies_Ingress_AllowSameNamespace),
					Egress:  to.Ptr(aks20260801.NetworkPolicies_Egress_AllowAll),
				},
				Labels: map[string]string{
					"team": "aso",
				},
				Annotations: map[string]string{
					"owner": "aso",
				},
			},
		},
	}

	tc.CreateResourceAndWait(namespace)

	tc.Expect(namespace.Status.Id).ToNot(BeNil())
	armId := *namespace.Status.Id

	props := namespace.Status.Properties
	tc.Expect(props).ToNot(BeNil())
	tc.Expect(props.ProvisioningState).To(Equal(to.Ptr(aks20260801.NamespaceProvisioningState_STATUS_Succeeded)))
	tc.Expect(props.AdoptionPolicy).To(Equal(to.Ptr(aks20260801.AdoptionPolicy_STATUS_Never)))
	tc.Expect(props.DeletePolicy).To(Equal(to.Ptr(aks20260801.DeletePolicy_STATUS_Delete)))
	tc.Expect(props.Labels).To(HaveKeyWithValue("team", "aso"))
	tc.Expect(props.Annotations).To(HaveKeyWithValue("owner", "aso"))
	tc.Expect(props.DefaultResourceQuota).ToNot(BeNil())
	tc.Expect(props.DefaultResourceQuota.CpuRequest).To(Equal(new("500m")))
	tc.Expect(props.DefaultResourceQuota.CpuLimit).To(Equal(new("1000m")))
	tc.Expect(props.DefaultResourceQuota.MemoryRequest).To(Equal(new("512Mi")))
	tc.Expect(props.DefaultResourceQuota.MemoryLimit).To(Equal(new("1Gi")))

	// Perform a simple patch
	old := namespace.DeepCopy()
	namespace.Spec.Properties.Labels["environment"] = "test"
	namespace.Spec.Properties.DefaultResourceQuota.MemoryLimit = new("2Gi")
	tc.PatchResourceAndWait(old, namespace)

	tc.Expect(namespace.Status.Properties).ToNot(BeNil())
	tc.Expect(namespace.Status.Properties.Labels).To(HaveKeyWithValue("environment", "test"))
	tc.Expect(namespace.Status.Properties.DefaultResourceQuota).ToNot(BeNil())
	tc.Expect(namespace.Status.Properties.DefaultResourceQuota.MemoryLimit).To(Equal(new("2Gi")))

	tc.DeleteResourceAndWait(namespace)

	// Ensure that the managed namespace was really deleted in Azure
	exists, retryAfter, err := tc.AzureClient.CheckExistenceWithGetByID(tc.Ctx, armId, string(aks20260801.APIVersion_Value))
	tc.Expect(err).ToNot(HaveOccurred())
	tc.Expect(retryAfter).To(BeZero())
	tc.Expect(exists).To(BeFalse())
}
