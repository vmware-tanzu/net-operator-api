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
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const targetSubnetPath = "/orgs/default/projects/project/vpcs/vpc/subnets/subnet"

func vdnSubnetLink(name string) *netv1alpha1.VDNSubnetLink {
	return &netv1alpha1.VDNSubnetLink{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: netv1alpha1.VDNSubnetLinkSpec{
			SourceVDN:  netv1alpha1.VSphereDistributedNetworkRef{Name: "source-vdn"},
			SubnetPath: targetSubnetPath,
			DVPGMappings: []netv1alpha1.VDNSubnetLinkDVPGMapping{
				{PortGroupID: "dvportgroup-100", PortSettingPath: targetSubnetPath + "/port-settings/first"},
				{PortGroupID: "dvportgroup-200", PortSettingPath: targetSubnetPath + "/port-settings/second"},
			},
		},
	}
}

func TestVDNSubnetLinkReferenceValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*netv1alpha1.VDNSubnetLink)
		field  string
	}{
		{"empty-source-name", func(o *netv1alpha1.VDNSubnetLink) { o.Spec.SourceVDN.Name = "" }, "sourceVDN"},
		{"bad-source-name", func(o *netv1alpha1.VDNSubnetLink) { o.Spec.SourceVDN.Name = "ns/vdn" }, "sourceVDN.name"},
		{"qualified-dvpg", func(o *netv1alpha1.VDNSubnetLink) {
			o.Spec.DVPGMappings[0].PortGroupID = "cm-1:dvportgroup-100"
		}, "portGroupID"},
		{"bad-subnet-path", func(o *netv1alpha1.VDNSubnetLink) { o.Spec.SubnetPath = "unqualified-subnet" }, "subnetPath"},
		{"no-mappings", func(o *netv1alpha1.VDNSubnetLink) { o.Spec.DVPGMappings = nil }, "dvpgMappings"},
		{"duplicate-dvpg", func(o *netv1alpha1.VDNSubnetLink) {
			o.Spec.DVPGMappings[1].PortGroupID = o.Spec.DVPGMappings[0].PortGroupID
		}, "dvpgMappings"},
		{"other-subnet", func(o *netv1alpha1.VDNSubnetLink) {
			o.Spec.DVPGMappings[0].PortSettingPath = targetSubnetPath + "-other/port-settings/first"
		}, "non-default child"},
		{"default-setting", func(o *netv1alpha1.VDNSubnetLink) {
			o.Spec.DVPGMappings[0].PortSettingPath = targetSubnetPath + "/port-settings/default"
		}, "non-default child"},
		{"duplicate-setting", func(o *netv1alpha1.VDNSubnetLink) {
			o.Spec.DVPGMappings[1].PortSettingPath = o.Spec.DVPGMappings[0].PortSettingPath
		}, "distinct DVPGs must reference distinct PortSettings"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			link := vdnSubnetLink(tc.name)
			tc.mutate(link)
			if err := k8sClient.Create(testCtx, link); !isRejected(err) || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("expected admission rejection containing %q, got %v", tc.field, err)
			}
		})
	}
}

func TestVDNSubnetLinkRejectsEmptyMappingFields(t *testing.T) {
	link := vdnSubnetLink("link-empty-fields")
	link.Spec.SourceVDN.Name = "empty-field-source"
	if err := k8sClient.Create(testCtx, link); err != nil {
		t.Fatal(err)
	}
	// A raw patch sends the empty string even for fields tagged omitempty.
	for _, tc := range []struct {
		field string
		path  string
	}{
		{"subnetPath", "/spec/subnetPath"},
		{"portGroupID", "/spec/dvpgMappings/0/portGroupID"},
		{"portSettingPath", "/spec/dvpgMappings/0/portSettingPath"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			patch := fmt.Sprintf(`[{"op":"replace","path":%q,"value":""}]`, tc.path)
			err := k8sClient.Patch(testCtx, link.DeepCopy(), client.RawPatch(types.JSONPatchType, []byte(patch)), client.DryRunAll)
			if !isRejected(err) || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("expected admission rejection for empty %s, got %v", tc.field, err)
			}
		})
	}
}

func TestVDNSubnetLinkReadiness(t *testing.T) {
	link := vdnSubnetLink("link-readiness")
	source := validVDS(link.Spec.SourceVDN.Name)
	source.Spec.PortGroupID = link.Spec.DVPGMappings[0].PortGroupID
	source.Spec.PortGroupIDs = []string{link.Spec.DVPGMappings[0].PortGroupID, link.Spec.DVPGMappings[1].PortGroupID}
	if err := k8sClient.Create(testCtx, source); err != nil {
		t.Fatalf("create source VDN: %v", err)
	}
	link.OwnerReferences = []metav1.OwnerReference{*metav1.NewControllerRef(source, netv1alpha1.SchemeGroupVersion.WithKind(vdsKind))}
	if err := k8sClient.Create(testCtx, link); err != nil {
		t.Fatalf("create link: %v", err)
	}
	if link.IsReadyFor(source) {
		t.Fatal("a new link should await verification")
	}

	alias := vdnSubnetLink("link-shared-dvpg")
	alias.Spec.SourceVDN.Name = "other-vdn"
	if err := k8sClient.Create(testCtx, alias); err != nil {
		t.Fatalf("create a second VDN link sharing the backing DVPGs: %v", err)
	}

	var links netv1alpha1.VDNSubnetLinkList
	if err := k8sClient.List(testCtx, &links, client.MatchingFields{"spec.sourceVDN.name": link.Spec.SourceVDN.Name}); err != nil {
		t.Fatalf("select links by source VDN: %v", err)
	}
	if len(links.Items) != 1 || links.Items[0].Name != link.Name {
		t.Fatalf("expected only link %q, got %v", link.Name, links.Items)
	}

	link.Status = &netv1alpha1.VDNSubnetLinkStatus{Conditions: []metav1.Condition{{
		Type:               netv1alpha1.VDNSubnetLinkReady,
		Status:             metav1.ConditionTrue,
		ObservedGeneration: link.Generation,
		LastTransitionTime: metav1.Now(),
		Reason:             "TargetVerified",
		Message:            "The target Subnet and PortSettings are ready.",
	}}}
	if err := k8sClient.Status().Update(testCtx, link); err != nil {
		t.Fatalf("update link status: %v", err)
	}
	if err := k8sClient.Get(testCtx, client.ObjectKeyFromObject(link), link); err != nil {
		t.Fatalf("read link status: %v", err)
	}
	if !link.IsReadyFor(source) {
		t.Fatal("expected the verified generation to be ready")
	}
	unowned := link.DeepCopy()
	unowned.OwnerReferences = nil
	if unowned.IsReadyFor(source) {
		t.Fatal("a link without the source owner reference should never be ready")
	}

	updated := link.DeepCopy()
	updated.Spec.DVPGMappings[1].PortSettingPath = targetSubnetPath + "/port-settings/replacement"
	if err := k8sClient.Update(testCtx, updated); err != nil {
		t.Fatalf("update target mapping: %v", err)
	}
	if updated.IsReadyFor(source) {
		t.Fatal("a changed target must be verified again")
	}

	updated.Spec.SourceVDN.Name = "replacement"
	if err := k8sClient.Update(testCtx, updated); !isRejected(err) || !strings.Contains(err.Error(), "sourceVDN is immutable") {
		t.Fatalf("expected sourceVDN immutability rejection, got %v", err)
	}

	if err := k8sClient.Delete(testCtx, source); err != nil {
		t.Fatalf("delete the source VDN: %v", err)
	}
	recreated := validVDS(source.Name)
	recreated.Spec = source.Spec
	if err := k8sClient.Create(testCtx, recreated); err != nil {
		t.Fatalf("recreate the source VDN: %v", err)
	}
	if link.IsReadyFor(recreated) {
		t.Fatal("a recreated VDN must never inherit the old link's readiness")
	}
}
