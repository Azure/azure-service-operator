// Copyright (c) Microsoft Corporation.
// Licensed under the MIT License.

package config

import (
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
)

// These are hardcoded because the init function that initializes them in azcore isn't in /cloud it's in /arm which
// we don't import.
const (
	DefaultEndpoint         = "https://management.azure.com"
	DefaultAudience         = "https://management.core.windows.net/"
	DefaultAADAuthorityHost = "https://login.microsoftonline.com/"
)

type Configuration struct {
	AzureAuthorityHost      string
	ResourceManagerEndpoint string
	ResourceManagerAudience string
}

// Cloud returns the cloud the configuration is using
func (v Configuration) Cloud() cloud.Configuration {
	// Special handling if we've got all the defaults just return the official public cloud
	// configuration
	hasDefaultAzureAuthorityHost := v.AzureAuthorityHost == "" || v.AzureAuthorityHost == DefaultAADAuthorityHost
	hasDefaultResourceManagerEndpoint := v.ResourceManagerEndpoint == "" || v.ResourceManagerEndpoint == DefaultEndpoint
	hasDefaultResourceManagerAudience := v.ResourceManagerAudience == "" || v.ResourceManagerAudience == DefaultAudience

	if hasDefaultResourceManagerEndpoint && hasDefaultResourceManagerAudience && hasDefaultAzureAuthorityHost {
		return cloud.AzurePublic
	}

	// We default here too to more easily support empty Values objects
	azureAuthorityHost := v.AzureAuthorityHost
	resourceManagerEndpoint := v.ResourceManagerEndpoint
	resourceManagerAudience := v.ResourceManagerAudience
	if azureAuthorityHost == "" {
		azureAuthorityHost = DefaultAADAuthorityHost
	}
	if resourceManagerAudience == "" {
		resourceManagerAudience = DefaultAudience
	}
	if resourceManagerEndpoint == "" {
		resourceManagerEndpoint = DefaultEndpoint
	}

	return cloud.Configuration{
		ActiveDirectoryAuthorityHost: azureAuthorityHost,
		Services: map[cloud.ServiceName]cloud.ServiceConfiguration{
			cloud.ResourceManager: {
				Endpoint: resourceManagerEndpoint,
				Audience: resourceManagerAudience,
			},
		},
	}
}

// ShouldDisableInstanceDiscovery reports whether Microsoft Entra instance discovery should be
// disabled when authenticating against the given authority host.
//
// MSAL only performs instance discovery against the authority host itself when that host is on its
// built-in list of well-known hosts; for any other host it sends the discovery request to
// login.microsoftonline.com. In disconnected or air-gapped clouds (for example Azure Government
// Secret and Top Secret) that endpoint is unreachable, so token acquisition fails unless instance
// discovery is disabled. Discovery is left enabled for the public, US Government and China clouds.
func ShouldDisableInstanceDiscovery(authorityHost string) bool {
	switch strings.TrimRight(authorityHost, "/") {
	case "",
		strings.TrimRight(cloud.AzurePublic.ActiveDirectoryAuthorityHost, "/"),
		strings.TrimRight(cloud.AzureGovernment.ActiveDirectoryAuthorityHost, "/"),
		strings.TrimRight(cloud.AzureChina.ActiveDirectoryAuthorityHost, "/"):
		return false
	default:
		return true
	}
}
