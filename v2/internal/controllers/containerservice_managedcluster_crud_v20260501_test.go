/*
Copyright (c) Microsoft Corporation.
Licensed under the MIT license.
*/

package controllers_test

import (
	"testing"

	. "github.com/onsi/gomega"

	aks "github.com/Azure/azure-service-operator/v2/api/containerservice/v20260501"
	managedidentity "github.com/Azure/azure-service-operator/v2/api/managedidentity/v1api20230131"
	"github.com/Azure/azure-service-operator/v2/internal/testcommon"
	"github.com/Azure/azure-service-operator/v2/internal/util/to"
	"github.com/Azure/azure-service-operator/v2/pkg/genruntime"
)

func Test_AKS_ManagedCluster_20260501_CRUD(t *testing.T) {
	t.Parallel()

	tc := globalTestContext.ForTest(t)
	tc.AzureRegion = new("westeurope") // TODO: the default test region of westus2 doesn't allow ds2_v2 at the moment

	rg := tc.CreateTestResourceGroupAndWait()

	cluster := &aks.ManagedCluster{
		ObjectMeta: tc.MakeObjectMeta("mc"),
		Spec: aks.ManagedCluster_Spec{
			Location:  tc.AzureRegion,
			Owner:     testcommon.AsOwner(rg),
			DnsPrefix: new("aso"),
			AgentPoolProfiles: []aks.ManagedClusterAgentPoolProfile{
				{
					Name:   new("ap1"),
					Count:  new(1),
					VmSize: new("Standard_D2s_v3"),
					OsType: to.Ptr(aks.ManagedClusterAgentPoolProfile_OsType_Linux),
					OsSKU:  to.Ptr(aks.OSSKU_AzureContainerLinux),
					Mode:   to.Ptr(aks.AgentPoolMode_System),
				},
			},
			Identity: &aks.ManagedClusterIdentity{
				Type: to.Ptr(aks.ResourceIdentityType_SystemAssigned),
			},
			OidcIssuerProfile: &aks.ManagedClusterOIDCIssuerProfile{
				Enabled: new(true),
			},
		},
	}

	identity := &managedidentity.UserAssignedIdentity{
		ObjectMeta: tc.MakeObjectMetaWithName(tc.Namer.GenerateName("mi")),
		Spec: managedidentity.UserAssignedIdentity_Spec{
			Location: tc.AzureRegion,
			Owner:    testcommon.AsOwner(rg),
		},
	}

	identityBinding := &aks.IdentityBinding{
		ObjectMeta: tc.MakeObjectMetaWithName("identitybinding1"),
		Spec: aks.IdentityBinding_Spec{
			Owner: testcommon.AsOwner(cluster),
			Properties: &aks.IdentityBindingProperties{
				ManagedIdentity: &aks.IdentityBindingManagedIdentityProfile{
					ResourceReference: &genruntime.ResourceReference{
						Group: managedidentity.GroupVersion.Group,
						Kind:  "UserAssignedIdentity",
						Name:  identity.Name,
					},
				},
			},
		},
	}

	tc.CreateResourcesAndWait(cluster, identity, identityBinding)

	tc.Expect(cluster.Status.Id).ToNot(BeNil())
	armId := *cluster.Status.Id
	tc.Expect(cluster.Status.AgentPoolProfiles).To(HaveLen(1))
	tc.Expect(cluster.Status.AgentPoolProfiles[0].OsSKU).ToNot(BeNil())
	tc.Expect(*cluster.Status.AgentPoolProfiles[0].OsSKU).To(Equal(aks.OSSKU_STATUS_AzureContainerLinux))
	tc.Expect(identity.Status.Id).ToNot(BeNil())
	tc.Expect(identityBinding.Status.Id).ToNot(BeNil())
	tc.Expect(identityBinding.Status.Properties).ToNot(BeNil())
	tc.Expect(identityBinding.Status.Properties.ManagedIdentity).ToNot(BeNil())
	tc.Expect(identityBinding.Status.Properties.ManagedIdentity.ResourceId).ToNot(BeNil())

	tc.RunParallelSubtests(
		testcommon.Subtest{
			Name: "AKS AgentPool CRUD",
			Test: func(tc *testcommon.KubePerTestContext) {
				AKS_ManagedCluster_AgentPool_20260501_CRUD(tc, cluster)
			},
		},
		testcommon.Subtest{
			Name: "AKS ManagedNamespace CRUD",
			Test: func(tc *testcommon.KubePerTestContext) {
				AKS_ManagedCluster_ManagedNamespace_20260501_CRUD(tc, cluster)
			},
		},
	)

	tc.DeleteResourcesAndWait(cluster, identity, identityBinding)

	// Ensure that the cluster was really deleted in Azure
	exists, retryAfter, err := tc.AzureClient.CheckExistenceWithGetByID(tc.Ctx, armId, string(aks.APIVersion_Value))
	tc.Expect(err).ToNot(HaveOccurred())
	tc.Expect(retryAfter).To(BeZero())
	tc.Expect(exists).To(BeFalse())
}

func AKS_ManagedCluster_AgentPool_20260501_CRUD(tc *testcommon.KubePerTestContext, cluster *aks.ManagedCluster) {
	osType := aks.ManagedClusterAgentPoolProfileProperties_OsType_Linux
	osSKU := aks.OSSKU_AzureContainerLinux

	agentPool := &aks.ManagedClustersAgentPool{
		ObjectMeta: tc.MakeObjectMetaWithName("ap2"),
		Spec: aks.ManagedClustersAgentPool_Spec{
			Owner:  testcommon.AsOwner(cluster),
			Count:  new(1),
			VmSize: new("Standard_D2s_v3"),
			OsType: &osType,
			OsSKU:  &osSKU,
			Mode:   to.Ptr(aks.AgentPoolMode_User),
		},
	}

	tc.CreateResourceAndWait(agentPool)
	defer tc.DeleteResourceAndWait(agentPool)

	tc.Expect(agentPool.Status.Id).ToNot(BeNil())
	tc.Expect(agentPool.Status.Count).To(Equal(new(1)))
	tc.Expect(agentPool.Status.OsType).ToNot(BeNil())
	tc.Expect(string(*agentPool.Status.OsType)).To(Equal(string(osType)))
	tc.Expect(agentPool.Status.OsSKU).ToNot(BeNil())
	tc.Expect(*agentPool.Status.OsSKU).To(Equal(aks.OSSKU_STATUS_AzureContainerLinux))
}

func AKS_ManagedCluster_ManagedNamespace_20260501_CRUD(tc *testcommon.KubePerTestContext, cluster *aks.ManagedCluster) {
	namespace := &aks.ManagedNamespace{
		ObjectMeta: tc.MakeObjectMetaWithName("team-a"),
		Spec: aks.ManagedNamespace_Spec{
			Location: tc.AzureRegion,
			Owner:    testcommon.AsOwner(cluster),
			Properties: &aks.NamespaceProperties{
				AdoptionPolicy: to.Ptr(aks.AdoptionPolicy_Never),
				DeletePolicy:   to.Ptr(aks.DeletePolicy_Delete),
				DefaultResourceQuota: &aks.ResourceQuota{
					CpuRequest:    new("500m"),
					CpuLimit:      new("1000m"),
					MemoryRequest: new("256Mi"),
					MemoryLimit:   new("512Mi"),
				},
				DefaultNetworkPolicy: &aks.NetworkPolicies{
					Ingress: to.Ptr(aks.NetworkPolicies_Ingress_AllowAll),
					Egress:  to.Ptr(aks.NetworkPolicies_Egress_AllowAll),
				},
				Labels: map[string]string{
					"environment": "test",
				},
			},
		},
	}

	tc.CreateResourceAndWait(namespace)

	tc.Expect(namespace.Status.Id).ToNot(BeNil())
	armId := *namespace.Status.Id
	tc.Expect(namespace.Status.Properties).ToNot(BeNil())
	tc.Expect(namespace.Status.Properties.Labels).To(HaveKeyWithValue("environment", "test"))
	tc.Expect(namespace.Status.Properties.DefaultResourceQuota).ToNot(BeNil())
	tc.Expect(namespace.Status.Properties.DefaultResourceQuota.CpuLimit).To(Equal(new("1000m")))

	old := namespace.DeepCopy()
	namespace.Spec.Properties.Labels["environment"] = "updated"
	tc.PatchResourceAndWait(old, namespace)
	tc.Expect(namespace.Status.Properties.Labels).To(HaveKeyWithValue("environment", "updated"))

	tc.DeleteResourceAndWait(namespace)

	exists, _, err := tc.AzureClient.CheckExistenceWithGetByID(tc.Ctx, armId, string(aks.APIVersion_Value))
	tc.Expect(err).ToNot(HaveOccurred())
	tc.Expect(exists).To(BeFalse())
}
