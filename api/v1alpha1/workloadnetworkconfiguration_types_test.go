// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import "testing"

func TestWorkloadNetworkConfigurationDeepCopyTier1Config(t *testing.T) {
	original := &WorkloadNetworkConfiguration{
		Spec: WorkloadNetworkConfigurationSpec{
			Providers: []NetworkProviderEntry{{SystemConfiguration: &WorkloadNetworkConfig{
				NSXTier1Config: &WLNCNSXTier1Config{
					NSXTier1Config: NSXTier1Config{NamespaceCIDRs: []string{"172.26.0.0/16"}},
					EdgeCluster:    "edge-original",
				},
			}}},
		},
	}
	copied := original.DeepCopy()
	copied.Spec.Providers[0].SystemConfiguration.NSXTier1Config.EdgeCluster = "edge-copy"
	copied.Spec.Providers[0].SystemConfiguration.NSXTier1Config.NamespaceCIDRs[0] = "172.27.0.0/16"
	got := original.Spec.Providers[0].SystemConfiguration.NSXTier1Config
	if got.EdgeCluster != "edge-original" || got.NamespaceCIDRs[0] != "172.26.0.0/16" {
		t.Fatalf("modifying the copy changed the original Tier-1 configuration: %#v", got)
	}
}
