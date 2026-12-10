// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"slices"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// VDNSubnetLinkReady indicates that Net Operator has verified the source VDN,
	// target Subnet and all mapped PortSettings for the observed generation.
	VDNSubnetLinkReady = "Ready"
)

// VDNSubnetLinkDVPGMapping associates a backing DVPG with its NSX PortSetting.
type VDNSubnetLinkDVPGMapping struct {
	// PortGroupID is the vCenter managed object ID of the backing port group
	// mapped by this entry. It must match one of the source VDN's backing port groups.
	// +required
	// +kubebuilder:validation:MaxLength=128
	// +kubebuilder:validation:Pattern=`^[^/[:space:]:]+$`
	PortGroupID string `json:"portGroupID,omitempty"`

	// PortSettingPath is the NSX Policy path of the DVPG's PortSetting.
	// +required
	// +kubebuilder:validation:MaxLength=1024
	// +kubebuilder:validation:Pattern=`^/orgs/[^/[:space:]?#]+/projects/[^/[:space:]?#]+/vpcs/[^/[:space:]?#]+/subnets/[^/[:space:]?#]+/port-settings/[^/[:space:]?#]+$`
	PortSettingPath string `json:"portSettingPath,omitempty"`
}

// VDNSubnetLinkSpec identifies the source VDN and its target NSX resources.
// +kubebuilder:validation:XValidation:rule="self.dvpgMappings.all(m, m.portSettingPath.startsWith(self.subnetPath + '/port-settings/') && !m.portSettingPath.endsWith('/default'))",message="each PortSetting must be a non-default child of subnetPath"
// +kubebuilder:validation:XValidation:rule="self.dvpgMappings.all(m, self.dvpgMappings.exists_one(other, m.portSettingPath == other.portSettingPath))",message="distinct DVPGs must reference distinct PortSettings"
type VDNSubnetLinkSpec struct {
	// SourceVDN identifies the original VSphereDistributedNetwork by name for
	// lookup. The matching owner reference identifies the source object by UID.
	// +required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="sourceVDN is immutable"
	SourceVDN VSphereDistributedNetworkRef `json:"sourceVDN,omitzero"`

	// SubnetPath is the NSX Policy path of the VLAN extension Subnet shared by
	// the source VDN's backing DVPGs.
	// +required
	// +kubebuilder:validation:MaxLength=1024
	// +kubebuilder:validation:Pattern=`^/orgs/[^/[:space:]?#]+/projects/[^/[:space:]?#]+/vpcs/[^/[:space:]?#]+/subnets/[^/[:space:]?#]+$`
	SubnetPath string `json:"subnetPath,omitempty"`

	// DVPGMappings contains one PortSetting for each backing DVPG of SourceVDN.
	// Other VDNs backed by the same DVPG can reference the same PortSetting.
	// +required
	// +listType=map
	// +listMapKey=portGroupID
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	DVPGMappings []VDNSubnetLinkDVPGMapping `json:"dvpgMappings,omitempty"`
}

// VDNSubnetLinkStatus contains the readiness information written by Net Operator.
type VDNSubnetLinkStatus struct {
	// Conditions report whether the current mapping has been verified. Net
	// Operator sets Ready=True after confirming the live source identities and
	// checking that the target Subnet and all mapped PortSettings are realized
	// and usable for staging.
	// +optional
	// +listType=map
	// +listMapKey=type
	// +kubebuilder:validation:MaxItems=8
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +genclient
// +genclient:nonNamespaced
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:subresource:status
// +kubebuilder:selectablefield:JSONPath=.spec.sourceVDN.name

// VDNSubnetLink maps a legacy VSphereDistributedNetwork to a target NSX VPC
// Subnet and the PortSettings needed to preserve its workload attachments.
// While a VDNSubnetLink references a VSphereDistributedNetwork, a webhook
// prevents that VSphereDistributedNetwork from being modified.
// The migration operator sets an owner reference to the source
// VSphereDistributedNetwork so Kubernetes garbage-collects the link when the
// source is deleted.
type VDNSubnetLink struct {
	metav1.TypeMeta `json:",inline"`
	// ObjectMeta describes this link and identifies its source VDN owner.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the mapping published by the migration operator.
	// +required
	Spec VDNSubnetLinkSpec `json:"spec,omitzero"`

	// Status reports Net Operator's verification of the current mapping.
	// The migration operator waits for this verification before staging workload
	// IPs and Service VIPs.
	// +optional
	Status *VDNSubnetLinkStatus `json:"status,omitempty"`
}

// IsReadyFor reports whether Net Operator verified this generation of the link
// for the current source VDN. Callers pass the live VDN to catch same-name
// recreation while garbage collection of an old link is pending.
func (link *VDNSubnetLink) IsReadyFor(source *VSphereDistributedNetwork) bool {
	if link.Status == nil || link.Generation == 0 || !link.DeletionTimestamp.IsZero() {
		return false
	}
	if source == nil || source.Name != link.Spec.SourceVDN.Name || source.UID == "" || !source.DeletionTimestamp.IsZero() {
		return false
	}
	condition := meta.FindStatusCondition(link.Status.Conditions, VDNSubnetLinkReady)
	if condition == nil || condition.Status != metav1.ConditionTrue || condition.ObservedGeneration != link.Generation {
		return false
	}
	return slices.ContainsFunc(link.OwnerReferences, func(owner metav1.OwnerReference) bool {
		return owner.APIVersion == SchemeGroupVersion.String() && owner.Kind == "VSphereDistributedNetwork" &&
			owner.Name == source.Name && owner.UID == source.UID
	})
}

// +kubebuilder:object:root=true

// VDNSubnetLinkList is a list of VDNSubnetLink objects.
type VDNSubnetLinkList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []VDNSubnetLink `json:"items"`
}

func init() {
	RegisterTypeWithScheme(&VDNSubnetLink{}, &VDNSubnetLinkList{})
}
