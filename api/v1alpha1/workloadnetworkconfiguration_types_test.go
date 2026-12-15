// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDefaultNetworkConfigsSerialization(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config DefaultNetworkConfigs
		want   string
	}{
		{name: "omitted providers", want: `{}`},
		{
			name: "VDS only",
			config: DefaultNetworkConfigs{VSphereDistributedConfig: &VSphereDistributedConfig{
				Networks: []VSphereDistributedNetworkRef{{Name: "network-a"}}, DefaultNetwork: "network-a",
			}},
			want: `{"vsphereDistributedConfig":{"networks":[{"name":"network-a"}],"defaultNetwork":"network-a"}}`,
		},
		{
			name:   "VPC only",
			config: DefaultNetworkConfigs{VPCConfig: &VPCConfig{VPC: "/infra/vpcs/vpc-a"}},
			want:   `{"vpcConfig":{"vpc":"/infra/vpcs/vpc-a"}}`,
		},
		{
			name:   "explicit empty Tier-1",
			config: DefaultNetworkConfigs{NSXTier1Config: &WLNCNSXTier1Config{}},
			want:   `{"nsxTier1Config":{}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.config)
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]interface{}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("unexpected provider configuration JSON: got %s, want %s", data, tc.want)
			}
		})
	}
}

func TestDefaultNetworkConfigsDeepCopy(t *testing.T) {
	t.Run("VDS", func(t *testing.T) {
		original := &DefaultNetworkConfigs{VSphereDistributedConfig: &VSphereDistributedConfig{
			Networks: []VSphereDistributedNetworkRef{{Name: "network-a"}}, DefaultNetwork: "network-a",
		}}
		copied := original.DeepCopy()
		copied.VSphereDistributedConfig.DefaultNetwork = "network-b"
		copied.VSphereDistributedConfig.Networks[0].Name = "network-b"
		if original.VSphereDistributedConfig.DefaultNetwork != "network-a" || original.VSphereDistributedConfig.Networks[0].Name != "network-a" {
			t.Fatal("modifying the copy changed the original VDS configuration")
		}
		if copied.VPCConfig != nil || copied.NSXTier1Config != nil {
			t.Fatal("copy populated an omitted provider configuration")
		}
	})
	t.Run("VPC", func(t *testing.T) {
		original := &DefaultNetworkConfigs{VPCConfig: &VPCConfig{
			VPC: "/infra/vpcs/vpc-a", DNSZones: []string{"zone-a"},
		}}
		copied := original.DeepCopy()
		copied.VPCConfig.VPC = "/infra/vpcs/vpc-b"
		copied.VPCConfig.DNSZones[0] = "zone-b"
		if original.VPCConfig.VPC != "/infra/vpcs/vpc-a" || original.VPCConfig.DNSZones[0] != "zone-a" {
			t.Fatal("modifying the copy changed the original VPC configuration")
		}
		if copied.VSphereDistributedConfig != nil || copied.NSXTier1Config != nil {
			t.Fatal("copy populated an omitted provider configuration")
		}
	})
}

func TestWorkloadNetworkConfigurationDeepCopyTier1Config(t *testing.T) {
	original := &WorkloadNetworkConfiguration{
		Spec: WorkloadNetworkConfigurationSpec{
			Providers: []NetworkProviderEntry{{SystemConfiguration: &DefaultNetworkConfigs{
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
