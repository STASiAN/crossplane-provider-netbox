# crossplane-provider-netbox

`crossplane-provider-netbox` is a [Crossplane](https://crossplane.io/) provider
for [NetBox](https://netboxlabs.com/docs/netbox/), the network source of truth
(IPAM and DCIM). It is built with [Upjet](https://github.com/crossplane/upjet)
code generation from the
[e-breuninger/netbox](https://registry.terraform.io/providers/e-breuninger/netbox/latest)
Terraform provider (v6.0.1) and exposes XRM-conformant managed resources for
the NetBox API.

## Installation

Install the provider with Crossplane v2.x:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-netbox
spec:
  package: ghcr.io/stasian/crossplane-provider-netbox:v0.1.0
```

## Configuration

Create a credentials secret and a `ProviderConfig`. The credentials JSON keys
mirror the Terraform provider attributes:

| Key | Type | Description |
| --- | --- | --- |
| `server_url` | string | URL of the NetBox instance, without `/api` (required) |
| `api_token` | string | API token, v1 or v2 (`nbt_<key>.<token>`) (required) |
| `allow_insecure_https` | bool | Accept invalid TLS certificates |
| `ca_cert_file` | string | PEM content of the CA certificates to verify NetBox with |
| `headers` | object | Extra headers sent with every request |
| `request_timeout` | number | HTTP request timeout in seconds, 5 to 600 (default 10) |
| `default_tags` | list of strings | Slugs of tags added to every object the provider manages |
| `skip_version_check` | bool | Do not ask NetBox for its version |
| `strip_trailing_slashes_from_url` | bool | Strip trailing slashes from `server_url` (default true) |

`ca_cert_file` holds the PEM content itself (at least one certificate, at most
1 MiB), not a path: a path is rejected. The content is written to a file in
the pod's temporary directory, because the Terraform provider only reads the
CA from a file. `request_timeout` outside 5 to 600 seconds is rejected: the
Terraform provider's client keeps it in a process-wide setting, so the value
of one `ProviderConfig` affects the requests of all of them. Booleans and the
timeout may also be given as strings (`"true"`, `"30"`), `headers` as a JSON
object in a string and `default_tags` as a comma-separated string.

The Terraform provider asks NetBox for its version each time it is configured,
which the controller does on every reconcile, only to warn about versions it
was not tested with (it lists 4.6.8 to 4.6.10; this provider is additionally
verified against NetBox 4.7.4). Set `skip_version_check` to save that request.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: netbox-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "server_url": "https://netbox.example.com",
      "api_token": "<api token>",
      "skip_version_check": true
    }
---
apiVersion: netbox.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: netbox-creds
      namespace: crossplane-system
      key: credentials
```

Then create managed resources, e.g.:

```yaml
apiVersion: netbox.m.crossplane.io/v1alpha1
kind: Site
metadata:
  name: ams1
  namespace: default
spec:
  forProvider:
    name: AMS1
    status: active
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
---
apiVersion: netbox.m.crossplane.io/v1alpha1
kind: Prefix
metadata:
  name: servers
  namespace: default
spec:
  forProvider:
    prefix: 10.20.0.0/24
    description: Server network
    siteIdRef:
      name: ams1
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
```

Sensitive arguments, such as a user's password or a webhook's secret, are read
from Kubernetes secrets (`passwordSecretRef`, `secretSecretRef`, ...). The
secret of a `Token`, which NetBox returns only when it creates the token, is
published in the connection secret as `attribute.token`. See
[`examples/`](examples/) and [`examples-generated/`](examples-generated/) for
more.

## Resource coverage

All 128 `netbox_*` resources of the Terraform provider are generated; none is
excluded. The kinds live in the `netbox.crossplane.io` group (cluster-scoped,
legacy) and `netbox.m.crossplane.io` (namespaced, Crossplane v2 style):

| Kind | Terraform resource |
| --- | --- |
| `ASN` | `netbox_asn` |
| `ASNRange` | `netbox_asn_range` |
| `Aggregate` | `netbox_aggregate` |
| `AvailableASN` | `netbox_available_asn` |
| `AvailableIPAddress` | `netbox_available_ip_address` |
| `AvailablePrefix` | `netbox_available_prefix` |
| `AvailableVLAN` | `netbox_available_vlan` |
| `Cable` | `netbox_cable` |
| `CableBundle` | `netbox_cable_bundle` |
| `Circuit` | `netbox_circuit` |
| `CircuitGroup` | `netbox_circuit_group` |
| `CircuitGroupAssignment` | `netbox_circuit_group_assignment` |
| `CircuitProvider` | `netbox_circuit_provider` |
| `CircuitProviderAccount` | `netbox_circuit_provider_account` |
| `CircuitProviderNetwork` | `netbox_circuit_provider_network` |
| `CircuitTermination` | `netbox_circuit_termination` |
| `CircuitType` | `netbox_circuit_type` |
| `Cluster` | `netbox_cluster` |
| `ClusterGroup` | `netbox_cluster_group` |
| `ClusterType` | `netbox_cluster_type` |
| `ConfigContext` | `netbox_config_context` |
| `ConfigContextProfile` | `netbox_config_context_profile` |
| `ConfigTemplate` | `netbox_config_template` |
| `ConsolePortTemplate` | `netbox_console_port_template` |
| `ConsoleServerPortTemplate` | `netbox_console_server_port_template` |
| `Contact` | `netbox_contact` |
| `ContactAssignment` | `netbox_contact_assignment` |
| `ContactGroup` | `netbox_contact_group` |
| `ContactRole` | `netbox_contact_role` |
| `CustomField` | `netbox_custom_field` |
| `CustomFieldChoiceSet` | `netbox_custom_field_choice_set` |
| `CustomLink` | `netbox_custom_link` |
| `DataSource` | `netbox_data_source` |
| `Device` | `netbox_device` |
| `DeviceBay` | `netbox_device_bay` |
| `DeviceBayTemplate` | `netbox_device_bay_template` |
| `DeviceConsolePort` | `netbox_device_console_port` |
| `DeviceConsoleServerPort` | `netbox_device_console_server_port` |
| `DeviceFrontPort` | `netbox_device_front_port` |
| `DeviceInterface` | `netbox_device_interface` |
| `DeviceInterfacePrimaryMACAddress` | `netbox_device_interface_primary_mac_address` |
| `DeviceModuleBay` | `netbox_device_module_bay` |
| `DeviceOOBIP` | `netbox_device_oob_ip` |
| `DevicePowerOutlet` | `netbox_device_power_outlet` |
| `DevicePowerPort` | `netbox_device_power_port` |
| `DeviceRearPort` | `netbox_device_rear_port` |
| `DeviceRole` | `netbox_device_role` |
| `DeviceTag` | `netbox_device_tag` |
| `DeviceType` | `netbox_device_type` |
| `EventRule` | `netbox_event_rule` |
| `ExportTemplate` | `netbox_export_template` |
| `FHRPGroup` | `netbox_fhrp_group` |
| `FHRPGroupAssignment` | `netbox_fhrp_group_assignment` |
| `FrontPortTemplate` | `netbox_front_port_template` |
| `Group` | `netbox_group` |
| `IKEPolicy` | `netbox_ike_policy` |
| `IKEProposal` | `netbox_ike_proposal` |
| `IPAMRole` | `netbox_ipam_role` |
| `IPAddress` | `netbox_ip_address` |
| `IPRange` | `netbox_ip_range` |
| `IPSecPolicy` | `netbox_ipsec_policy` |
| `IPSecProfile` | `netbox_ipsec_profile` |
| `IPSecProposal` | `netbox_ipsec_proposal` |
| `InterfaceTemplate` | `netbox_interface_template` |
| `InventoryItem` | `netbox_inventory_item` |
| `InventoryItemRole` | `netbox_inventory_item_role` |
| `InventoryItemTemplate` | `netbox_inventory_item_template` |
| `L2VPN` | `netbox_l2vpn` |
| `L2VPNTermination` | `netbox_l2vpn_termination` |
| `Location` | `netbox_location` |
| `MACAddress` | `netbox_mac_address` |
| `Manufacturer` | `netbox_manufacturer` |
| `Module` | `netbox_module` |
| `ModuleBayTemplate` | `netbox_module_bay_template` |
| `ModuleType` | `netbox_module_type` |
| `ModuleTypeProfile` | `netbox_module_type_profile` |
| `NotificationGroup` | `netbox_notification_group` |
| `Owner` | `netbox_owner` |
| `OwnerGroup` | `netbox_owner_group` |
| `Permission` | `netbox_permission` |
| `Platform` | `netbox_platform` |
| `PowerFeed` | `netbox_power_feed` |
| `PowerOutletTemplate` | `netbox_power_outlet_template` |
| `PowerPanel` | `netbox_power_panel` |
| `PowerPortTemplate` | `netbox_power_port_template` |
| `Prefix` | `netbox_prefix` |
| `PrimaryIP` | `netbox_primary_ip` |
| `RIR` | `netbox_rir` |
| `Rack` | `netbox_rack` |
| `RackGroup` | `netbox_rack_group` |
| `RackReservation` | `netbox_rack_reservation` |
| `RackRole` | `netbox_rack_role` |
| `RackType` | `netbox_rack_type` |
| `RearPortTemplate` | `netbox_rear_port_template` |
| `Region` | `netbox_region` |
| `RouteTarget` | `netbox_route_target` |
| `Service` | `netbox_service` |
| `ServiceTemplate` | `netbox_service_template` |
| `Site` | `netbox_site` |
| `SiteGroup` | `netbox_site_group` |
| `Tag` | `netbox_tag` |
| `Tenant` | `netbox_tenant` |
| `TenantGroup` | `netbox_tenant_group` |
| `Token` | `netbox_token` |
| `User` | `netbox_user` |
| `VLAN` | `netbox_vlan` |
| `VLANGroup` | `netbox_vlan_group` |
| `VLANTranslationPolicy` | `netbox_vlan_translation_policy` |
| `VLANTranslationRule` | `netbox_vlan_translation_rule` |
| `VPNTunnel` | `netbox_vpn_tunnel` |
| `VPNTunnelGroup` | `netbox_vpn_tunnel_group` |
| `VPNTunnelTermination` | `netbox_vpn_tunnel_termination` |
| `VRF` | `netbox_vrf` |
| `VirtualChassis` | `netbox_virtual_chassis` |
| `VirtualChassisMaster` | `netbox_virtual_chassis_master` |
| `VirtualCircuit` | `netbox_virtual_circuit` |
| `VirtualCircuitTermination` | `netbox_virtual_circuit_termination` |
| `VirtualCircuitType` | `netbox_virtual_circuit_type` |
| `VirtualDeviceContext` | `netbox_virtual_device_context` |
| `VirtualDisk` | `netbox_virtual_disk` |
| `VirtualMachine` | `netbox_virtual_machine` |
| `VirtualMachineInterface` | `netbox_virtual_machine_interface` |
| `VirtualMachineInterfacePrimaryMACAddress` | `netbox_virtual_machine_interface_primary_mac_address` |
| `VirtualMachineType` | `netbox_virtual_machine_type` |
| `Webhook` | `netbox_webhook` |
| `WirelessLAN` | `netbox_wireless_lan` |
| `WirelessLANGroup` | `netbox_wireless_lan_group` |
| `WirelessLink` | `netbox_wireless_link` |

### External names

NetBox assigns ids itself, so the external name of an object is its NetBox id
(`12`). To adopt an existing object, set the `crossplane.io/external-name`
annotation to its id; without the annotation the object is always created, and
NetBox rejects it if it clashes with an existing one (`site with this name
already exists.`).

The companion kinds, which set one property of an object that another kind
owns, are named after that object:

| Kind | External name |
| --- | --- |
| `PrimaryIP` | `device/<device id>` or `vm/<virtual machine id>` |
| `DeviceOOBIP` | `<device id>` |
| `DeviceTag` | `<device id>/<tag slug>` |
| `VirtualChassisMaster` | `<virtual chassis id>` |
| `DeviceInterfacePrimaryMACAddress` | `<interface id>` |
| `VirtualMachineInterfacePrimaryMACAddress` | `<interface id>` |

`AvailableASN`, `AvailableIPAddress`, `AvailablePrefix` and `AvailableVLAN`
let NetBox pick the next free value of a range, prefix or VLAN group when they
are created, and manage the allocated object like `ASN`, `IPAddress`, `Prefix`
and `VLAN` do afterwards. The allocation is repeated only if the object is
deleted in NetBox.

### References

Arguments that hold the id of another object (`siteId`, `tenantId`,
`deviceTypeId`, `taggedVlanIds`, ...) can be set directly or resolved from
other managed resources with `*Ref` / `*Selector` fields. Arguments whose name
is shared by several kinds refer to the one that fits the resource: `roleId`
is a `DeviceRole` for a `Device` or `VirtualMachine`, an `IPAMRole` for a
`Prefix`, `VLAN`, `IPRange` or `ASN`, a `RackRole` for a `Rack`; `groupId` is
the `TenantGroup`, `SiteGroup`, `VLANGroup`, `RackGroup` ... of the resource;
`parentId` is an object of the same kind.

There is no reference for:

- polymorphic ids, whose kind is named by a sibling `*Type` argument
  (`scopeId`, `assignedObjectId`, `terminationId`, `parentObjectId`,
  `objectId`, `componentId`, `memberId`, `interfaceId`, `actionObjectId`).
  Prefer the typed aliases the Terraform provider offers, which do have
  references: `siteId`/`locationId`/`regionId`/`siteGroupId` for a scope,
  `deviceInterfaceId`/`virtualMachineInterfaceId` for an assigned object;
- the id lists of the `aSide`/`bSide` of a `Cable`;
- tags, which are assigned by slug (`tags: [crossplane]`), and `tagSlug` of a
  `DeviceTag`;
- deprecated aliases of other arguments.

A reference is resolved once. If the referenced object is deleted in NetBox
and Crossplane creates it again, it gets a new id: clear the resolved `*Id`
of the resources that refer to it to have it resolved again.

### Unset arguments

Values that NetBox or the Terraform provider compute for arguments you leave
unset (`slug`, `status`, `customFields`, the `scopeType`/`scopeId` behind a
`siteId`, ...) are reported in `status.atProvider` but are deliberately not
copied into `spec.forProvider`. The Terraform provider gives an unset argument
a meaning that late initialization would destroy: an unset `slug` follows the
name, unset `customFields` or the `asnIds` of a `Site` are left to whoever
else manages them, and aliases of the same assignment cannot be set together.

Managing the same property from two resources makes them fight: a `Device`
that declares `tags` removes the tag a `DeviceTag` adds, so use one or the
other for a device.

## Security considerations

- Do not set the `DEBUG` or `SWAGGER_DEBUG` environment variables on the
  provider pod (e.g. through a `DeploymentRuntimeConfig`): they make the HTTP
  client dump every request to the log, including the `Authorization` header,
  that is the API tokens of all `ProviderConfig`s.
- `IKEPolicy` `presharedKey`, `DataSource` `parameters` and `Webhook`
  `additionalHeaders` are kept in plain text in `spec` and
  `status.atProvider`, readable by anyone allowed to `get` these resources.
  Restrict RBAC on them accordingly. Moving them to Secrets is a breaking API
  change that is not made yet.

## Development

```bash
make submodules   # initialize the build submodule
make generate     # regenerate APIs/controllers from the Terraform schema
make build        # build binaries and packages
make run          # run the controller out-of-cluster against $KUBECONFIG
```

The Terraform provider runs in-process (upjet no-fork mode with the Terraform
Plugin Framework). Upstream keeps its code under `internal/`, which Go does not
allow importing from another module, so `make generate` copies the sources of
`TERRAFORM_PROVIDER_VERSION` into
[`third_party/terraform-provider-netbox`](third_party/terraform-provider-netbox)
(MPL-2.0, see its `LICENSE`) with
[`hack/sync-tf-provider.sh`](hack/sync-tf-provider.sh). To upgrade the
Terraform provider, bump `TERRAFORM_PROVIDER_VERSION` in the `Makefile`, align
the `go-netbox` and `go-openapi` versions in `go.mod` with the ones upstream
pins, record the commit of the new tag in
[`third_party/terraform-provider-netbox/COMMIT`](third_party/terraform-provider-netbox/COMMIT)
(the sync fails when the tag does not resolve to it, see the script's header),
and run `make generate`.

## Releasing

Push a `v*` tag; the [`publish`](.github/workflows/publish.yml) workflow builds
the multi-arch package, pushes it to
`ghcr.io/stasian/crossplane-provider-netbox` (and to
`xpkg.upbound.io/stasian` when the `XPKG_ACCESS_ID` / `XPKG_TOKEN` secrets are
set) and creates the GitHub release.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/STASiAN/crossplane-provider-netbox/issues).

## Licensing

crossplane-provider-netbox is under the Apache 2.0 license. The vendored
Terraform provider in `third_party/` is under the Mozilla Public License 2.0.
