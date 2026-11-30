package config

import "github.com/crossplane/upjet/v2/pkg/config"

// referenceMap lists the arguments that hold the NetBox id of the same kind
// of object in every resource that has them. Upjet generates a *Ref and a
// *Selector field for each of them.
var referenceMap = map[string]string{
	"asn_ids":                      "netbox_asn",
	"asn_range_id":                 "netbox_asn_range",
	"bundle_id":                    "netbox_cable_bundle",
	"choice_set_id":                "netbox_custom_field_choice_set",
	"circuit_group_id":             "netbox_circuit_group",
	"circuit_id":                   "netbox_circuit",
	"circuit_provider_account_id":  "netbox_circuit_provider_account",
	"circuit_provider_id":          "netbox_circuit_provider",
	"circuit_provider_network_id":  "netbox_circuit_provider_network",
	"circuit_type_id":              "netbox_circuit_type",
	"cluster_group_id":             "netbox_cluster_group",
	"cluster_group_ids":            "netbox_cluster_group",
	"cluster_id":                   "netbox_cluster",
	"cluster_ids":                  "netbox_cluster",
	"cluster_type_id":              "netbox_cluster_type",
	"cluster_type_ids":             "netbox_cluster_type",
	"config_template_id":           "netbox_config_template",
	"contact_id":                   "netbox_contact",
	"default_platform_id":          "netbox_platform",
	"device_id":                    "netbox_device",
	"device_interface_id":          "netbox_device_interface",
	"device_role_ids":              "netbox_device_role",
	"device_type_id":               "netbox_device_type",
	"device_type_ids":              "netbox_device_type",
	"export_target_ids":            "netbox_route_target",
	"ike_policy_id":                "netbox_ike_policy",
	"ike_proposal_ids":             "netbox_ike_proposal",
	"import_target_ids":            "netbox_route_target",
	"installed_device_id":          "netbox_device",
	"interface_a_id":               "netbox_device_interface",
	"interface_b_id":               "netbox_device_interface",
	"ip_address_id":                "netbox_ip_address",
	"ip_address_ids":               "netbox_ip_address",
	"ip_range_id":                  "netbox_ip_range",
	"ipsec_policy_id":              "netbox_ipsec_policy",
	"ipsec_profile_id":             "netbox_ipsec_profile",
	"ipsec_proposal_ids":           "netbox_ipsec_proposal",
	"l2vpn_id":                     "netbox_l2vpn",
	"lag_device_interface_id":      "netbox_device_interface",
	"location_id":                  "netbox_location",
	"location_ids":                 "netbox_location",
	"mac_address_id":               "netbox_mac_address",
	"manufacturer_id":              "netbox_manufacturer",
	"module_bay_id":                "netbox_device_module_bay",
	"module_id":                    "netbox_module",
	"module_type_id":               "netbox_module_type",
	"nat_inside_id":                "netbox_ip_address",
	"outside_ip_address_id":        "netbox_ip_address",
	"owner_group_id":               "netbox_owner_group",
	"owner_id":                     "netbox_owner",
	"parent_device_interface_id":   "netbox_device_interface",
	"parent_prefix_id":             "netbox_prefix",
	"parent_region_id":             "netbox_region",
	"platform_id":                  "netbox_platform",
	"platform_ids":                 "netbox_platform",
	"power_panel_id":               "netbox_power_panel",
	"power_port_template_id":       "netbox_power_port_template",
	"prefix_id":                    "netbox_prefix",
	"primary_ip4_id":               "netbox_ip_address",
	"primary_ip6_id":               "netbox_ip_address",
	"provider_network_id":          "netbox_circuit_provider_network",
	"qinq_svlan_id":                "netbox_vlan",
	"rack_id":                      "netbox_rack",
	"rack_type_id":                 "netbox_rack_type",
	"region_id":                    "netbox_region",
	"region_ids":                   "netbox_region",
	"rir_id":                       "netbox_rir",
	"site_group_id":                "netbox_site_group",
	"site_group_ids":               "netbox_site_group",
	"site_id":                      "netbox_site",
	"site_ids":                     "netbox_site",
	"tagged_vlan_ids":              "netbox_vlan",
	"tenant_group_ids":             "netbox_tenant_group",
	"tenant_id":                    "netbox_tenant",
	"tenant_ids":                   "netbox_tenant",
	"untagged_vlan_id":             "netbox_vlan",
	"user_group_ids":               "netbox_group",
	"user_id":                      "netbox_user",
	"user_ids":                     "netbox_user",
	"vdc_ids":                      "netbox_virtual_device_context",
	"virtual_chassis_id":           "netbox_virtual_chassis",
	"virtual_circuit_id":           "netbox_virtual_circuit",
	"virtual_circuit_type_id":      "netbox_virtual_circuit_type",
	"virtual_machine_id":           "netbox_virtual_machine",
	"virtual_machine_interface_id": "netbox_virtual_machine_interface",
	"virtual_machine_type_id":      "netbox_virtual_machine_type",
	"vlan_id":                      "netbox_vlan",
	"vlan_translation_policy_id":   "netbox_vlan_translation_policy",
	"vpn_tunnel_group_id":          "netbox_vpn_tunnel_group",
	"vpn_tunnel_id":                "netbox_vpn_tunnel",
	"vrf_id":                       "netbox_vrf",
	"wireless_lan_ids":             "netbox_wireless_lan",
}

// Arguments whose target depends on the resource they belong to.
const (
	argBridgeID   = "bridge_id"
	argGroupID    = "group_id"
	argGroupIDs   = "group_ids"
	argParentID   = "parent_id"
	argProfileID  = "profile_id"
	argRearPortID = "rear_port_id"
	argRoleID     = "role_id"
)

// resourceReferenceMap lists, per resource, the arguments whose name alone
// does not tell which kind of object they identify.
//
// Left without a reference on purpose:
//   - polymorphic ids, whose kind is given by a sibling *_type argument:
//     action_object_id, assigned_object_id, component_id, interface_id,
//     member_id, object_id, parent_object_id, scope_id, termination_id, and
//     the typed id lists of a cable's a_side/b_side;
//   - deprecated aliases (nat_inside_address_id, tunnel_group_id,
//     power_port_id of a power outlet template, ...), which have a referenced
//     successor;
//   - arguments that are not NetBox ids despite their name: group_id of an
//     FHRP group (the protocol group number), tunnel_id of a VPN tunnel,
//     and the free-form facility_id, part_id, service_id and xconnect_id.
var resourceReferenceMap = map[string]map[string]string{
	"netbox_asn":                       {argRoleID: "netbox_ipam_role"},
	"netbox_available_asn":             {argRoleID: "netbox_ipam_role"},
	"netbox_available_prefix":          {argRoleID: "netbox_ipam_role"},
	"netbox_available_vlan":            {argRoleID: "netbox_ipam_role", argGroupID: "netbox_vlan_group"},
	"netbox_config_context":            {argProfileID: "netbox_config_context_profile"},
	"netbox_contact":                   {argGroupIDs: "netbox_contact_group"},
	"netbox_contact_assignment":        {argRoleID: "netbox_contact_role"},
	"netbox_contact_group":             {argParentID: "netbox_contact_group"},
	"netbox_device":                    {argRoleID: "netbox_device_role"},
	"netbox_device_front_port":         {argRearPortID: "netbox_device_rear_port"},
	"netbox_device_interface":          {argBridgeID: "netbox_device_interface"},
	"netbox_device_power_outlet":       {"power_port_id": "netbox_device_power_port"},
	"netbox_device_role":               {argParentID: "netbox_device_role"},
	"netbox_fhrp_group_assignment":     {argGroupID: "netbox_fhrp_group"},
	"netbox_front_port_template":       {argRearPortID: "netbox_rear_port_template"},
	"netbox_interface_template":        {argBridgeID: "netbox_interface_template"},
	"netbox_inventory_item":            {argRoleID: "netbox_inventory_item_role", argParentID: "netbox_inventory_item"},
	"netbox_inventory_item_template":   {argRoleID: "netbox_inventory_item_role", argParentID: "netbox_inventory_item_template"},
	"netbox_ip_range":                  {argRoleID: "netbox_ipam_role"},
	"netbox_location":                  {argParentID: "netbox_location"},
	"netbox_module_type":               {argProfileID: "netbox_module_type_profile"},
	"netbox_notification_group":        {argGroupIDs: "netbox_group"},
	"netbox_permission":                {argGroupIDs: "netbox_group"},
	"netbox_platform":                  {argParentID: "netbox_platform"},
	"netbox_prefix":                    {argRoleID: "netbox_ipam_role"},
	"netbox_rack":                      {argRoleID: "netbox_rack_role", argGroupID: "netbox_rack_group"},
	"netbox_site":                      {argGroupID: "netbox_site_group"},
	"netbox_site_group":                {argParentID: "netbox_site_group"},
	"netbox_tenant":                    {argGroupID: "netbox_tenant_group"},
	"netbox_tenant_group":              {argParentID: "netbox_tenant_group"},
	"netbox_user":                      {argGroupIDs: "netbox_group"},
	"netbox_virtual_machine":           {argRoleID: "netbox_device_role"},
	"netbox_virtual_machine_interface": {argBridgeID: "netbox_virtual_machine_interface", argParentID: "netbox_virtual_machine_interface"},
	"netbox_vlan":                      {argRoleID: "netbox_ipam_role", argGroupID: "netbox_vlan_group"},
	"netbox_wireless_lan":              {argGroupID: "netbox_wireless_lan_group"},
	"netbox_wireless_lan_group":        {argParentID: "netbox_wireless_lan_group"},
}

// References wires the id arguments of every resource to the resources they
// identify. Read-only attributes, such as the rir_id NetBox derives for an
// allocated ASN, are not arguments and get no reference.
func References() config.ResourceOption {
	return func(r *config.Resource) {
		for arg, target := range referenceMap {
			addReference(r, arg, target)
		}
		for arg, target := range resourceReferenceMap[r.Name] {
			addReference(r, arg, target)
		}
	}
}

func addReference(r *config.Resource, arg, target string) {
	s, ok := r.TerraformResource.Schema[arg]
	if !ok || (!s.Optional && !s.Required) {
		return
	}
	r.References[arg] = config.Reference{TerraformName: target}
}
