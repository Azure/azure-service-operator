/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package config

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
)

func TestShouldDisableInstanceDiscovery(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		authorityHost string
		expected      bool
	}{
		"empty authority host uses the public cloud": {
			authorityHost: "",
			expected:      false,
		},
		"public cloud": {
			authorityHost: cloud.AzurePublic.ActiveDirectoryAuthorityHost,
			expected:      false,
		},
		"public cloud without trailing slash": {
			authorityHost: "https://login.microsoftonline.com",
			expected:      false,
		},
		"ASO default authority host": {
			authorityHost: DefaultAADAuthorityHost,
			expected:      false,
		},
		"US Government cloud": {
			authorityHost: cloud.AzureGovernment.ActiveDirectoryAuthorityHost,
			expected:      false,
		},
		"China cloud": {
			authorityHost: cloud.AzureChina.ActiveDirectoryAuthorityHost,
			expected:      false,
		},
		"disconnected cloud": {
			authorityHost: "https://login.disconnected.example/",
			expected:      true,
		},
		"disconnected cloud without trailing slash": {
			authorityHost: "https://login.disconnected.example",
			expected:      true,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			g.Expect(ShouldDisableInstanceDiscovery(c.authorityHost)).To(Equal(c.expected))
		})
	}
}
