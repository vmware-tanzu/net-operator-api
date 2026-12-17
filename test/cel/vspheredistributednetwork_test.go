// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package cel_test

import (
	"fmt"
	"strings"
	"testing"

	netv1alpha1 "github.com/vmware-tanzu/net-operator-api/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const vdsAPIVersion = "netoperator.vmware.com/v1alpha1"
const vdsKind = "VSphereDistributedNetwork"

// validVDS returns a minimal valid VSphereDistributedNetwork using
// IPAssignmentModeStaticPool, the mode that requires gateway/subnetMask.
func validVDS(name string) *netv1alpha1.VSphereDistributedNetwork {
	return &netv1alpha1.VSphereDistributedNetwork{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: netv1alpha1.VSphereDistributedNetworkSpec{
			PortGroupID:      "dvportgroup-1",
			IPAssignmentMode: netv1alpha1.IPAssignmentModeStaticPool,
			Gateway:          "10.0.0.1",
			SubnetMask:       "255.255.255.0",
		},
	}
}

// unstrVDS builds an unstructured VSphereDistributedNetwork, merging extra
// spec fields onto a minimal valid base (portGroupID only).
func unstrVDS(name string, extraSpec map[string]interface{}) *unstructured.Unstructured {
	spec := map[string]interface{}{
		"portGroupID": "dvportgroup-1",
	}
	for k, v := range extraSpec {
		spec[k] = v
	}
	return &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": vdsAPIVersion,
			"kind":       vdsKind,
			"metadata": map[string]interface{}{
				"name": name,
			},
			"spec": spec,
		},
	}
}

func TestVSphereDistributedNetwork_MinimalValid_Admitted(t *testing.T) {
	obj := validVDS("vds-minimal")
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()
}

func TestVSphereDistributedNetwork_MissingPortGroupID_Rejected(t *testing.T) {
	obj := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": vdsAPIVersion,
			"kind":       vdsKind,
			"metadata":   map[string]interface{}{"name": "vds-no-portgroup"},
			"spec":       map[string]interface{}{},
		},
	}
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for missing portGroupID, got: %v", err)
	}
}

// --- name validation ---

func TestVSphereDistributedNetwork_NameTooLong_Rejected(t *testing.T) {
	obj := validVDS(strings.Repeat("a", 254))
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for name exceeding 253 characters, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_NameUppercase_Rejected(t *testing.T) {
	obj := validVDS("VDS-Uppercase")
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for uppercase name, got: %v", err)
	}
}

// --- ipAssignmentMode enum and immutability ---

func TestVSphereDistributedNetwork_InvalidIPAssignmentMode_Rejected(t *testing.T) {
	obj := validVDS("vds-bad-mode")
	obj.Spec.IPAssignmentMode = "bogus-mode"
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for invalid ipAssignmentMode, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_IPAssignmentModeChange_Rejected(t *testing.T) {
	obj := validVDS("vds-mode-immutable")
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()

	latest := &netv1alpha1.VSphereDistributedNetwork{}
	if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), latest); err != nil {
		t.Fatalf("get: %v", err)
	}
	latest.Spec.IPAssignmentMode = netv1alpha1.IPAssignmentModeDHCP
	latest.Spec.Gateway = ""
	latest.Spec.SubnetMask = ""
	if err := k8sClient.Update(testCtx, latest); !isRejected(err) {
		t.Fatalf("expected rejection for changing immutable ipAssignmentMode, got: %v", err)
	}
}

// --- dhcp/none mode: IPv4 gateway and subnetMask must be empty ---

func TestVSphereDistributedNetwork_DHCPWithGateway_Rejected(t *testing.T) {
	obj := unstrVDS("vds-dhcp-gateway", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeDHCP),
		"gateway":          "10.0.0.1",
	})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for gateway set under dhcp mode, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_DHCPWithSubnetMask_Rejected(t *testing.T) {
	obj := unstrVDS("vds-dhcp-subnetmask", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeDHCP),
		"subnetMask":       "255.255.255.0",
	})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for subnetMask set under dhcp mode, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_DHCPWithAddressRanges_Rejected(t *testing.T) {
	obj := unstrVDS("vds-dhcp-ranges", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeDHCP),
		"addressRanges": []interface{}{
			map[string]interface{}{"address": "10.0.0.10", "count": int64(4)},
		},
	})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for addressRanges set under dhcp mode, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_DHCPWithIPPools_Rejected(t *testing.T) {
	obj := unstrVDS("vds-dhcp-ippools", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeDHCP),
		"ipPools": []interface{}{
			map[string]interface{}{"name": "pool-1"},
		},
	})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for ipPools set under dhcp mode, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_NoneMode_Admitted(t *testing.T) {
	obj := unstrVDS("vds-none-mode", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeNone),
	})
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()
}

func TestVSphereDistributedNetwork_StaticFieldsByAssignmentMode(t *testing.T) {
	static := netv1alpha1.IPAssignmentModeStaticPool
	dhcp := netv1alpha1.IPAssignmentModeDHCP
	none := netv1alpha1.IPAssignmentModeNone
	for _, tc := range []struct {
		name      string
		ipv4Mode  netv1alpha1.IPAssignmentModeType
		ipv6Mode  netv1alpha1.IPAssignmentModeType
		addresses []string
		poolRef   bool
		wantError string
	}{
		{name: "ipv6-only-static", ipv4Mode: none, ipv6Mode: static, addresses: []string{"2001:db8::10"}, poolRef: true},
		{name: "ipv6-only-dhcp", ipv4Mode: none, ipv6Mode: dhcp},
		{name: "ipv6-only-dhcp-with-ranges", ipv4Mode: none, ipv6Mode: dhcp, addresses: []string{"2001:db8::10"}, wantError: "addressRanges must be empty"},
		{name: "ipv6-only-dhcp-with-pool-refs", ipv4Mode: none, ipv6Mode: dhcp, poolRef: true, wantError: "ipPools must be empty"},
		{name: "dual-stack-static", ipv4Mode: static, ipv6Mode: static, addresses: []string{"10.0.0.10", "2001:db8::10"}, poolRef: true},
		{name: "ipv4-only-static", ipv4Mode: static, addresses: []string{"10.0.0.10"}, poolRef: true},
		{name: "legacy-unset-mode", addresses: []string{"10.0.0.10"}, poolRef: true},
		{name: "dual-stack-dhcp", ipv4Mode: dhcp, ipv6Mode: dhcp},
		{name: "dual-stack-dhcp-with-ranges", ipv4Mode: dhcp, ipv6Mode: dhcp, addresses: []string{"2001:db8::10"}, wantError: "addressRanges must be empty"},
		{name: "dual-stack-dhcp-with-pool-refs", ipv4Mode: dhcp, ipv6Mode: dhcp, poolRef: true, wantError: "ipPools must be empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obj := validVDS(tc.name)
			obj.Spec.IPAssignmentMode = tc.ipv4Mode
			obj.Spec.IPv6AssignmentMode = tc.ipv6Mode
			if tc.ipv4Mode == dhcp || tc.ipv4Mode == none {
				obj.Spec.Gateway = ""
				obj.Spec.SubnetMask = ""
			}
			if tc.ipv6Mode == static {
				prefix := int32(64)
				obj.Spec.IPv6Gateway = "2001:db8::1"
				obj.Spec.IPv6Prefix = &prefix
			}
			for _, address := range tc.addresses {
				obj.Spec.AddressRanges = append(obj.Spec.AddressRanges,
					netv1alpha1.VSphereDistributedNetworkIPRange{Address: address, Count: 4})
			}
			if tc.poolRef {
				obj.Spec.IPPools = []netv1alpha1.IPPoolReference{{Name: "pool-1"}}
			}

			err := k8sClient.Create(testCtx, obj, client.DryRunAll)
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("expected admission, got: %v", err)
				}
			} else if !isRejected(err) || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("expected rejection with %q, got: %v", tc.wantError, err)
			}
		})
	}
}

func TestVSphereDistributedNetwork_IPv6OnlyStaticUpdate(t *testing.T) {
	prefix := int32(64)
	obj := &netv1alpha1.VSphereDistributedNetwork{
		ObjectMeta: metav1.ObjectMeta{Name: "vds-ipv6-only-static-update"},
		Spec: netv1alpha1.VSphereDistributedNetworkSpec{
			PortGroupID:        "dvportgroup-1",
			IPAssignmentMode:   netv1alpha1.IPAssignmentModeNone,
			IPv6AssignmentMode: netv1alpha1.IPAssignmentModeStaticPool,
			IPv6Gateway:        "2001:db8::1",
			IPv6Prefix:         &prefix,
			AddressRanges: []netv1alpha1.VSphereDistributedNetworkIPRange{
				{Address: "2001:db8::10", Count: 4},
			},
		},
	}
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()

	obj.Spec.IPPools = []netv1alpha1.IPPoolReference{{Name: "pool-1"}}
	if err := k8sClient.Update(testCtx, obj); err != nil {
		t.Fatalf("expected admission when adding an IPv6 pool reference, got: %v", err)
	}

	obj.Spec.IPAssignmentMode = netv1alpha1.IPAssignmentModeDHCP
	if err := k8sClient.Update(testCtx, obj); !isRejected(err) || !strings.Contains(err.Error(), "ipAssignmentMode is immutable") {
		t.Fatalf("expected rejection for changing the IPv4 mode on an IPv6-only VDN, got: %v", err)
	}
}

// --- staticpool/unset mode: gateway/subnetMask are required ---

func TestVSphereDistributedNetwork_StaticPoolMissingGateway_Rejected(t *testing.T) {
	obj := unstrVDS("vds-static-no-gateway", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeStaticPool),
		"subnetMask":       "255.255.255.0",
	})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for missing gateway under staticpool mode, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_StaticPoolMissingSubnetMask_Rejected(t *testing.T) {
	obj := unstrVDS("vds-static-no-subnetmask", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeStaticPool),
		"gateway":          "10.0.0.1",
	})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for missing subnetMask under staticpool mode, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_UnsetModeRequiresGatewayAndSubnetMask_Rejected(t *testing.T) {
	// ipAssignmentMode unset behaves like staticpool for this rule.
	obj := unstrVDS("vds-unset-mode-no-gw", map[string]interface{}{})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for missing gateway/subnetMask with ipAssignmentMode unset, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_StaticPoolValid_Admitted(t *testing.T) {
	obj := validVDS("vds-static-valid")
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()
}

// --- addressRanges field validation ---

func TestVSphereDistributedNetwork_AddressRangeInvalidAddress_Rejected(t *testing.T) {
	obj := validVDS("vds-bad-range-address")
	obj.Spec.AddressRanges = []netv1alpha1.VSphereDistributedNetworkIPRange{
		{Address: "not-an-ip", Count: 4},
	}
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for invalid address range address, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_AddressRangeZeroCount_Rejected(t *testing.T) {
	obj := validVDS("vds-zero-count")
	obj.Spec.AddressRanges = []netv1alpha1.VSphereDistributedNetworkIPRange{
		{Address: "10.0.0.10", Count: 0},
	}
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for addressRange count of 0, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_AddressRangeValid_Admitted(t *testing.T) {
	obj := validVDS("vds-valid-range")
	obj.Spec.AddressRanges = []netv1alpha1.VSphereDistributedNetworkIPRange{
		{Address: "10.0.0.10", Count: 4},
		{Address: "fe80::1", Count: 8},
	}
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()
}

func TestVSphereDistributedNetwork_TooManyAddressRanges_Rejected(t *testing.T) {
	ranges := make([]netv1alpha1.VSphereDistributedNetworkIPRange, 1025)
	for i := range ranges {
		ranges[i] = netv1alpha1.VSphereDistributedNetworkIPRange{
			Address: fmt.Sprintf("10.%d.%d.1", i/256, i%256),
			Count:   1,
		}
	}
	obj := validVDS("vds-too-many-ranges")
	obj.Spec.AddressRanges = ranges
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for 1025 addressRanges (maxItems=1024), got: %v", err)
	}
}

// --- DefaultPortConfig / VlanSpec / MacManagementPolicy ---

func TestVSphereDistributedNetwork_VlanInvalidType_Rejected(t *testing.T) {
	obj := unstrVDS("vds-bad-vlan-type", map[string]interface{}{
		"ipAssignmentMode": string(netv1alpha1.IPAssignmentModeNone),
	})
	obj.Object["status"] = map[string]interface{}{
		"defaultPortConfig": map[string]interface{}{
			"vlan": map[string]interface{}{"type": "bogus-vlan-type"},
		},
	}
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for invalid vlan type, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_StatusValidVlanAndMacPolicy_Admitted(t *testing.T) {
	obj := validVDS("vds-status-vlan-mac")
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()

	latest := &netv1alpha1.VSphereDistributedNetwork{}
	if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), latest); err != nil {
		t.Fatalf("get: %v", err)
	}
	vlanID := int32(100)
	latest.Status = netv1alpha1.VSphereDistributedNetworkStatus{
		DefaultPortConfig: &netv1alpha1.VSphereDistributedPortConfig{
			Vlan: &netv1alpha1.VlanSpec{
				Type:   netv1alpha1.VLANTypeStandard,
				VlanID: &vlanID,
			},
			MacManagementPolicy: &netv1alpha1.MacManagementPolicy{
				MacLearningPolicy: &netv1alpha1.MacLearningPolicy{
					Enabled: true,
				},
			},
		},
	}
	if err := k8sClient.Update(testCtx, latest); err != nil {
		t.Fatalf("expected admission for valid status vlan/mac policy, got: %v", err)
	}
}

func TestVSphereDistributedNetwork_VlanIDOutOfRange_Rejected(t *testing.T) {
	vlanID := int32(4095)
	obj := validVDS("vds-vlan-out-of-range")
	obj.Status = netv1alpha1.VSphereDistributedNetworkStatus{
		DefaultPortConfig: &netv1alpha1.VSphereDistributedPortConfig{
			Vlan: &netv1alpha1.VlanSpec{
				Type:   netv1alpha1.VLANTypeStandard,
				VlanID: &vlanID,
			},
		},
	}
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for vlanID above maximum (4094), got: %v", err)
	}
}

func TestVSphereDistributedNetwork_MacLearningPolicyInvalidLimitPolicy_Rejected(t *testing.T) {
	badPolicy := netv1alpha1.MacLimitPolicyType("bogus-policy")
	obj := validVDS("vds-bad-mac-limit-policy")
	obj.Status = netv1alpha1.VSphereDistributedNetworkStatus{
		DefaultPortConfig: &netv1alpha1.VSphereDistributedPortConfig{
			MacManagementPolicy: &netv1alpha1.MacManagementPolicy{
				MacLearningPolicy: &netv1alpha1.MacLearningPolicy{
					Enabled:     true,
					LimitPolicy: &badPolicy,
				},
			},
		},
	}
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) {
		t.Fatalf("expected rejection for invalid macLearningPolicy.limitPolicy, got: %v", err)
	}
}

// --- portGroupIDs ---

// pgVDS builds an unstructured VSphereDistributedNetwork with portGroupID dvportgroup-1 and
// ipAssignmentMode dhcp (so no gateway/subnetMask is needed). When ids is nil, portGroupIDs is
// left unset.
func pgVDS(name string, ids []string) *unstructured.Unstructured {
	extra := map[string]interface{}{"ipAssignmentMode": "dhcp"}
	if ids != nil {
		list := make([]interface{}, len(ids))
		for i, id := range ids {
			list[i] = id
		}
		extra["portGroupIDs"] = list
	}
	return unstrVDS(name, extra)
}

func TestVSphereDistributedNetwork_PortGroupIDsUnset_Admitted(t *testing.T) {
	obj := pgVDS("vds-pgids-unset", nil)
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()
}

func TestVSphereDistributedNetwork_PortGroupIDsEmpty_Admitted(t *testing.T) {
	obj := pgVDS("vds-pgids-empty", []string{})
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()
}

func TestVSphereDistributedNetwork_PortGroupIDsPrimaryFirst_Admitted(t *testing.T) {
	obj := pgVDS("vds-pgids-primary-first", []string{"dvportgroup-1", "dvportgroup-2"})
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()

	got := &netv1alpha1.VSphereDistributedNetwork{}
	if err := k8sClient.Get(testCtx, client.ObjectKey{Name: "vds-pgids-primary-first"}, got); err != nil {
		t.Fatalf("get: %v", err)
	}
	if ids := got.Spec.EffectivePortGroupIDs(); len(ids) != 2 || ids[0] != "dvportgroup-1" || ids[1] != "dvportgroup-2" {
		t.Fatalf("expected stored order [dvportgroup-1 dvportgroup-2], got %v", ids)
	}
}

func TestVSphereDistributedNetwork_PortGroupIDsPrimaryNotFirst_Rejected(t *testing.T) {
	obj := pgVDS("vds-pgids-primary-not-first", []string{"dvportgroup-2", "dvportgroup-1"})
	const msg = "portGroupIDs[0] must equal portGroupID when portGroupIDs is set"
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) || !strings.Contains(err.Error(), msg) {
		t.Fatalf("expected rejection containing %q, got: %v", msg, err)
	}
}

func TestVSphereDistributedNetwork_PortGroupIDsPrimaryMissing_Rejected(t *testing.T) {
	obj := pgVDS("vds-pgids-primary-missing", []string{"dvportgroup-2", "dvportgroup-3"})
	const msg = "portGroupIDs[0] must equal portGroupID when portGroupIDs is set"
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) || !strings.Contains(err.Error(), msg) {
		t.Fatalf("expected rejection containing %q, got: %v", msg, err)
	}
}

func TestVSphereDistributedNetwork_PortGroupIDsDuplicate_Rejected(t *testing.T) {
	obj := pgVDS("vds-pgids-duplicate", []string{"dvportgroup-1", "dvportgroup-1"})
	const msg = "portGroupIDs must not contain duplicate entries"
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) || !strings.Contains(err.Error(), msg) {
		t.Fatalf("expected rejection containing %q, got: %v", msg, err)
	}
}

func TestVSphereDistributedNetwork_PortGroupIDsAtMaxItems_Admitted(t *testing.T) {
	ids := make([]string, 32)
	for i := range ids {
		ids[i] = fmt.Sprintf("dvportgroup-%d", i+1)
	}
	obj := pgVDS("vds-pgids-max", ids)
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("expected admission, got: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()
}

func TestVSphereDistributedNetwork_PortGroupIDsTooMany_Rejected(t *testing.T) {
	ids := make([]string, 33)
	for i := range ids {
		ids[i] = fmt.Sprintf("dvportgroup-%d", i+1)
	}
	obj := pgVDS("vds-pgids-too-many", ids)
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) || !strings.Contains(err.Error(), "Too many") {
		t.Fatalf("expected rejection containing %q, got: %v", "Too many", err)
	}
}

func TestVSphereDistributedNetwork_PortGroupIDsItemTooLong_Rejected(t *testing.T) {
	obj := pgVDS("vds-pgids-item-too-long", []string{"dvportgroup-1", strings.Repeat("a", 65)})
	if err := k8sClient.Create(testCtx, obj); !isRejected(err) || !strings.Contains(err.Error(), "Too long") {
		t.Fatalf("expected rejection containing %q, got: %v", "Too long", err)
	}
}

// TestVSphereDistributedNetwork_UpdateWithoutPortGroupIDs_Admitted verifies that an object
// written without portGroupIDs (as by a client built against an older API) stays updatable.
func TestVSphereDistributedNetwork_UpdateWithoutPortGroupIDs_Admitted(t *testing.T) {
	obj := validVDS("vds-update-no-pgids")
	if err := k8sClient.Create(testCtx, obj); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer func() { _ = k8sClient.Delete(testCtx, obj) }()

	latest := &netv1alpha1.VSphereDistributedNetwork{}
	if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(obj), latest); err != nil {
		t.Fatalf("get: %v", err)
	}
	latest.Spec.Gateway = "10.0.0.254"
	if err := k8sClient.Update(testCtx, latest); err != nil {
		t.Fatalf("expected update admission, got: %v", err)
	}
}
