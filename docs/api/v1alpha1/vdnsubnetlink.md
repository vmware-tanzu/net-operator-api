# VDNSubnetLink

<!-- Generated from the VDNSubnetLink CRD OpenAPI schema. -->

VDNSubnetLink maps a legacy VSphereDistributedNetwork to a target NSX VPC Subnet and the PortSettings needed to preserve its workload attachments. The creator sets an owner reference to the source VSphereDistributedNetwork so cascading deletion removes the link when its source is deleted.

- API version: `netoperator.vmware.com/v1alpha1`
- Resource: `vdnsubnetlinks` (cluster-scoped)
- Selectable field: `spec.sourceVDN.name`
- Subresource: `status`
- [CRD manifest](vdnsubnetlink.yaml)

## `spec`

Required object. spec identifies the source and target of the mapping.

| Field | Type | Required in parent | Description |
| --- | --- | --- | --- |
| `spec.dvpgMappings` | array | Yes | dvpgMappings contains one PortSetting for each backing DVPG of sourceVDN. Other VDNs backed by the same DVPG can reference the same PortSetting. 1–64 entries. Keyed by `dvpgID`. |
| `spec.dvpgMappings[].dvpgID` | string | Yes | dvpgID is the managed object ID of the DVPG in the Supervisor's vCenter. Maximum length 128. Pattern: `^[^/[:space:]:]+$`. |
| `spec.dvpgMappings[].portSettingPath` | string | Yes | portSettingPath is the NSX Policy path of the DVPG's PortSetting. Maximum length 1024. Pattern: `^/orgs/[^/[:space:]?#]+/projects/[^/[:space:]?#]+/vpcs/[^/[:space:]?#]+/subnets/[^/[:space:]?#]+/port-settings/[^/[:space:]?#]+$`. |
| `spec.sourceVDN` | object | Yes | sourceVDN identifies the original VSphereDistributedNetwork by name for lookup. The matching owner reference identifies the source object by UID. |
| `spec.sourceVDN.name` | string | Yes | name is the name of the VSphereDistributedNetwork resource. Length 1–253. Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`. |
| `spec.subnetPath` | string | Yes | subnetPath is the NSX Policy path of the VLAN extension Subnet shared by the source VDN's backing DVPGs. Maximum length 1024. Pattern: `^/orgs/[^/[:space:]?#]+/projects/[^/[:space:]?#]+/vpcs/[^/[:space:]?#]+/subnets/[^/[:space:]?#]+$`. |

Validation rules

- each PortSetting must be a non-default child of subnetPath.
- distinct DVPGs must reference distinct PortSettings.
- sourceVDN is immutable.

## `status`

Optional object. status describes whether the current mapping is usable.

| Field | Type | Required in parent | Description |
| --- | --- | --- | --- |
| `status.conditions` | array | No | conditions report whether the current mapping has been verified. Net Operator sets Ready=True after confirming the live source identities and checking that the target Subnet and all mapped PortSettings are realized and usable for staging. Up to 8 entries. Keyed by `type`. |
| `status.conditions[].lastTransitionTime` | string | Yes | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable. Format: `date-time`. |
| `status.conditions[].message` | string | Yes | message is a human readable message indicating details about the transition. This may be an empty string. Maximum length 32768. |
| `status.conditions[].observedGeneration` | integer | No | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance. Format: `int64`. Minimum: 0. |
| `status.conditions[].reason` | string | Yes | reason contains a programmatic identifier indicating the reason for the condition's last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty. Length 1–1024. Pattern: `^[A-Za-z]([A-Za-z0-9_,:]*[A-Za-z0-9_])?$`. |
| `status.conditions[].status` | string | Yes | status of the condition, one of True, False, Unknown. Allowed values: `True`, `False`, `Unknown`. |
| `status.conditions[].type` | string | Yes | type of condition in CamelCase or in foo.example.com/CamelCase. Maximum length 316. Pattern: `^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/)?(([A-Za-z0-9][-A-Za-z0-9_.]*)?[A-Za-z0-9])$`. |
