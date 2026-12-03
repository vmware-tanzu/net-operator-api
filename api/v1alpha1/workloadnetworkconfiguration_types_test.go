// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import "testing"

func TestWorkloadNetworkConfigurationDeepCopyTier1Config(t *testing.T) {
	original := &WorkloadNetworkConfiguration{
		Spec: WorkloadNetworkConfigurationSpec{
			Providers: []NetworkProviderEntry{{SystemConfiguration: &NamespaceNetworkConfig{
				NSXTier1Config: &NSXTier1Config{EdgeCluster: "edge-original"},
			}}},
		},
	}
	copied := original.DeepCopy()
	copied.Spec.Providers[0].SystemConfiguration.NSXTier1Config.EdgeCluster = "edge-copy"
	if got := original.Spec.Providers[0].SystemConfiguration.NSXTier1Config.EdgeCluster; got != "edge-original" {
		t.Fatalf("modifying the copy changed the original edge cluster: %q", got)
	}
}
