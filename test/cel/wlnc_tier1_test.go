// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package cel_test

import (
	netv1alpha1 "github.com/vmware-tanzu/net-operator-api/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"strings"
	"testing"
)

func TestTier1LoadBalancerSize(t *testing.T) {
	for _, resource := range []string{"WLNC", "NNC"} {
		t.Run(resource, func(t *testing.T) {
			for _, tc := range []struct {
				name  string
				value interface{}
				valid bool
			}{
				{name: "SMALL", value: "SMALL", valid: true},
				{name: "MEDIUM", value: "MEDIUM", valid: true},
				{name: "LARGE", value: "LARGE", valid: true},
				{name: "omitted", valid: true},
				{name: "Small", value: "Small"},
				{name: "Medium", value: "Medium"},
				{name: "Large", value: "Large"},
				{name: "lowercase", value: "small"},
				{name: "empty", value: ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					config := map[string]interface{}{}
					if tc.value != nil {
						config["loadBalancerSize"] = tc.value
					}
					obj := unstrNNC("test-lb-size", map[string]interface{}{"type": "nsx-tier1", "nsxTier1Config": config})
					if resource == "WLNC" {
						obj = unstrWNC(wncDefaultName, map[string]interface{}{
							"providers": []interface{}{map[string]interface{}{
								"type": "nsx-tier1", "systemConfiguration": map[string]interface{}{"nsxTier1Config": config},
							}},
							"activeSystemProvider": "nsx-tier1",
						})
					}
					err := k8sClient.Create(testCtx, obj)
					if !tc.valid {
						if err == nil {
							_ = k8sClient.Delete(testCtx, obj)
						}
						if !isRejected(err) || !strings.Contains(err.Error(), "loadBalancerSize") {
							t.Fatalf("expected loadBalancerSize validation error, got: %v", err)
						}
						return
					}
					if err != nil {
						t.Fatalf("create: %v", err)
					}
					t.Cleanup(func() { _ = k8sClient.Delete(testCtx, obj) })
					var cfg *netv1alpha1.NSXTier1Config
					if resource == "WLNC" {
						typed := &netv1alpha1.WorkloadNetworkConfiguration{}
						if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), typed); err != nil {
							t.Fatal(err)
						}
						cfg = &typed.Spec.Providers[0].SystemConfiguration.NSXTier1Config.NSXTier1Config
					} else {
						typed := &netv1alpha1.NamespaceNetworkConfiguration{}
						if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), typed); err != nil {
							t.Fatal(err)
						}
						cfg = typed.Spec.NSXTier1Config
					}
					want := ""
					if tc.value != nil {
						want = tc.value.(string)
					}
					if cfg == nil || string(cfg.LoadBalancerSize) != want {
						t.Fatalf("unexpected LB size: %#v", cfg)
					}
				})
			}
		})
	}
}

func TestTier1EdgeClusterSchemaScope(t *testing.T) {
	for _, tc := range []struct {
		name     string
		path     []string
		wantEdge bool
	}{
		{name: "workloadnetworkconfigurations.netoperator.vmware.com", path: []string{"providers", "items", "systemConfiguration", "nsxTier1Config"}, wantEdge: true},
		{name: "namespacenetworkconfigurations.netoperator.vmware.com", path: []string{"nsxTier1Config"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			crd := &unstructured.Unstructured{}
			crd.SetAPIVersion("apiextensions.k8s.io/v1")
			crd.SetKind("CustomResourceDefinition")
			if err := k8sClient.Get(testCtx, client.ObjectKey{Name: tc.name}, crd); err != nil {
				t.Fatal(err)
			}
			versions, _, err := unstructured.NestedSlice(crd.Object, "spec", "versions")
			if err != nil || len(versions) == 0 {
				t.Fatalf("read CRD versions: %v", err)
			}
			version, ok := versions[0].(map[string]interface{})
			if !ok {
				t.Fatal("unexpected CRD version")
			}
			path := []string{"schema", "openAPIV3Schema", "properties", "spec", "properties"}
			for _, part := range tc.path {
				path = append(path, part)
				if part != "providers" {
					path = append(path, "properties")
				}
			}
			fields, found, err := unstructured.NestedMap(version, path...)
			if err != nil || !found {
				t.Fatalf("missing Tier-1 schema: %v", err)
			}
			_, hasEdge := fields["edgeCluster"]
			if hasEdge != tc.wantEdge {
				t.Fatalf("edgeCluster present = %t, want %t", hasEdge, tc.wantEdge)
			}
			if _, ok := fields["tier0Gateway"]; !ok {
				t.Fatal("common Tier-1 fields were not flattened")
			}
		})
	}
}

func TestNamespaceNetworkConfiguration_EdgeClusterUnknown(t *testing.T) {
	obj := unstrNNC("test-unknown-edge", map[string]interface{}{
		"type": "nsx-tier1", "nsxTier1Config": map[string]interface{}{"edgeCluster": "edge-policy-id"},
	})
	if err := k8sClient.Create(testCtx, obj, client.FieldValidation("Strict")); !isRejected(err) || !strings.Contains(err.Error(), "edgeCluster") {
		t.Fatalf("expected strict unknown field rejection, got: %v", err)
	}
	obj = unstrNNC("test-unknown-edge", map[string]interface{}{
		"type": "nsx-tier1", "nsxTier1Config": map[string]interface{}{},
	})
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = k8sClient.Delete(testCtx, obj) })
	if err := unstructured.SetNestedField(obj.Object, "edge-policy-id", "spec", "nsxTier1Config", "edgeCluster"); err != nil {
		t.Fatal(err)
	}
	if err := k8sClient.Update(testCtx, obj, client.FieldValidation("Strict")); !isRejected(err) || !strings.Contains(err.Error(), "edgeCluster") {
		t.Fatalf("expected strict update rejection, got: %v", err)
	}
}

func TestWorkloadNetworkConfiguration_Tier1InheritedImmutability(t *testing.T) {
	obj := unstrWNC(wncDefaultName, map[string]interface{}{
		"providers": []interface{}{map[string]interface{}{
			"type": "nsx-tier1", "systemConfiguration": map[string]interface{}{
				"nsxTier1Config": map[string]interface{}{"edgeCluster": "edge-id", "tier0Gateway": "t0-original"},
			},
		}},
		"activeSystemProvider": "nsx-tier1",
	})
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = k8sClient.Delete(testCtx, obj) })
	got := &netv1alpha1.WorkloadNetworkConfiguration{}
	if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), got); err != nil {
		t.Fatal(err)
	}
	got.Spec.Providers[0].SystemConfiguration.NSXTier1Config.Tier0Gateway = "t0-updated"
	if err := k8sClient.Update(testCtx, got); !isRejected(err) || !strings.Contains(err.Error(), "tier0Gateway is immutable once set") {
		t.Fatalf("expected inherited T0 immutability rejection, got: %v", err)
	}
}

func TestWorkloadNetworkConfiguration_Tier1EdgeCluster(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edge  interface{}
		valid bool
	}{
		{name: "policy ID", edge: "edge-policy-id", valid: true},
		{name: "omitted", valid: true},
		{name: "empty", edge: ""},
		{name: "policy path", edge: "/infra/sites/default/enforcement-points/default/edge-clusters/id"},
		{name: "too long", edge: strings.Repeat("a", 257)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tier1 := map[string]interface{}{}
			if tc.edge != nil {
				tier1["edgeCluster"] = tc.edge
			}
			obj := unstrWNC(wncDefaultName, map[string]interface{}{
				"providers": []interface{}{map[string]interface{}{
					"type": "nsx-tier1", "systemConfiguration": map[string]interface{}{"nsxTier1Config": tier1},
				}},
				"activeSystemProvider": "nsx-tier1",
			})
			err := k8sClient.Create(testCtx, obj)
			if !tc.valid {
				if err == nil {
					_ = k8sClient.Delete(testCtx, obj)
					t.Fatal("expected invalid edgeCluster to be rejected")
				}
				if !isRejected(err) || !strings.Contains(err.Error(), "edgeCluster") {
					t.Fatalf("expected edgeCluster validation error, got: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected admission, got: %v", err)
			}
			defer func() { _ = k8sClient.Delete(testCtx, obj) }()
			if tc.edge != nil {
				fetched := unstrWNC(wncDefaultName, nil)
				if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), fetched); err != nil {
					t.Fatalf("read WLNC: %v", err)
				}
				providers, _, err := unstructured.NestedSlice(fetched.Object, "spec", "providers")
				if err != nil || len(providers) != 1 {
					t.Fatalf("read providers: %v, %v", providers, err)
				}
				provider, ok := providers[0].(map[string]interface{})
				if !ok {
					t.Fatalf("unexpected provider: %v", providers[0])
				}
				got, found, err := unstructured.NestedString(provider, "systemConfiguration", "nsxTier1Config", "edgeCluster")
				if err != nil || !found || got != tc.edge {
					t.Fatalf("edgeCluster = %q, found %t, error %v; want %q", got, found, err, tc.edge)
				}
			}
		})
	}
}

func TestWorkloadNetworkConfiguration_Tier0GatewayID(t *testing.T) {
	for _, value := range []string{"ContainerT0", "/infra/tier-0s/ContainerT0"} {
		t.Run(value, func(t *testing.T) {
			obj := &netv1alpha1.WorkloadNetworkConfiguration{
				ObjectMeta: metav1.ObjectMeta{Name: wncDefaultName},
				Spec: netv1alpha1.WorkloadNetworkConfigurationSpec{
					ActiveSystemProvider: netv1alpha1.NetworkProviderNSXTier1,
					Providers: []netv1alpha1.NetworkProviderEntry{{
						Type: netv1alpha1.NetworkProviderNSXTier1,
						SystemConfiguration: &netv1alpha1.WorkloadNetworkConfig{
							NSXTier1Config: &netv1alpha1.WLNCNSXTier1Config{NSXTier1Config: netv1alpha1.NSXTier1Config{Tier0Gateway: value}},
						},
					}},
				},
			}
			if err := k8sClient.Create(testCtx, obj); err != nil {
				t.Fatalf("create WLNC: %v", err)
			}
			t.Cleanup(func() { _ = k8sClient.Delete(testCtx, obj) })
			got := &netv1alpha1.WorkloadNetworkConfiguration{}
			if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), got); err != nil {
				t.Fatalf("read WLNC: %v", err)
			}
			cfg := got.Spec.Providers[0].SystemConfiguration.NSXTier1Config
			if cfg == nil || cfg.Tier0Gateway != value {
				t.Fatalf("tier0Gateway was not retained: %#v", cfg)
			}
		})
	}
}

func TestWorkloadNetworkConfiguration_Tier1NetworkConfig(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mode        netv1alpha1.NSXTier1RoutingMode
		egressCIDRs []string
		valid       bool
	}{
		{name: "NAT", mode: netv1alpha1.NSXTier1RoutingModeNAT, egressCIDRs: []string{"192.168.124.0/24"}, valid: true},
		{name: "Routed", mode: netv1alpha1.NSXTier1RoutingModeRouted, valid: true},
		{name: "NAT without egress", mode: netv1alpha1.NSXTier1RoutingModeNAT},
		{name: "Routed with egress", mode: netv1alpha1.NSXTier1RoutingModeRouted, egressCIDRs: []string{"192.168.124.0/24"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obj := &netv1alpha1.WorkloadNetworkConfiguration{
				ObjectMeta: metav1.ObjectMeta{Name: wncDefaultName},
				Spec: netv1alpha1.WorkloadNetworkConfigurationSpec{
					ActiveSystemProvider: netv1alpha1.NetworkProviderNSXTier1,
					Providers: []netv1alpha1.NetworkProviderEntry{{
						Type: netv1alpha1.NetworkProviderNSXTier1,
						SystemConfiguration: &netv1alpha1.WorkloadNetworkConfig{NSXTier1Config: &netv1alpha1.WLNCNSXTier1Config{
							EdgeCluster: "edge-policy-id", NSXTier1Config: netv1alpha1.NSXTier1Config{
								Tier0Gateway: "ContainerT0", NamespaceCIDRs: []string{"172.26.0.0/16"},
								IngressCIDRs: []string{"192.168.123.0/24"}, EgressCIDRs: tc.egressCIDRs,
								SubnetPrefixLength: 28, RoutingMode: tc.mode,
							}}},
					}},
				},
			}
			err := k8sClient.Create(testCtx, obj)
			if !tc.valid {
				if !isRejected(err) {
					t.Fatalf("expected invalid routing configuration to be rejected, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("create WLNC: %v", err)
			}
			t.Cleanup(func() { _ = k8sClient.Delete(testCtx, obj) })
			got := &netv1alpha1.WorkloadNetworkConfiguration{}
			if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), got); err != nil {
				t.Fatalf("read WLNC: %v", err)
			}
			cfg := got.Spec.Providers[0].SystemConfiguration.NSXTier1Config
			if cfg == nil || cfg.Tier0Gateway != "ContainerT0" || cfg.EdgeCluster != "edge-policy-id" || cfg.RoutingMode != tc.mode {
				t.Fatalf("Tier-1 configuration not retained: %#v", cfg)
			}
		})
	}
}
