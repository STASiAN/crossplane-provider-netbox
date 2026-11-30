package config

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/pkg/errors"
)

// NetBox assigns object ids server-side, so the external name of every
// resource is the Terraform `id`. Two things differ from upjet's stock
// IdentifierFromProvider:
//
//   - Most ids are numbers. Upjet carries the id as a string, which converts
//     to a number fine except for the empty one of a resource that has not
//     been created yet.
//   - The companion resources (PrimaryIP, DeviceTag, ...) have string ids
//     that their Read parses, and it fails on an empty one instead of
//     reporting the resource missing.
//
// Both are solved the same way: until the external name is known the id is a
// placeholder that is well-formed but cannot exist (NetBox ids start at 1), so
// the first observation reports the resource missing and it gets created.

// numericID is the external name configuration of resources whose Terraform
// id is the numeric NetBox id.
var numericID = idFromProvider("0")

// companionID is the external name configuration of the hand-written
// companion resources of the Terraform provider, whose string id names the
// object they attach to: `<id>`, `<device id>/<tag slug>` or
// `device/<id>` / `vm/<id>`.
func companionID(placeholder string) config.ExternalName {
	return idFromProvider(placeholder)
}

func idFromProvider(placeholder string) config.ExternalName {
	e := config.IdentifierFromProvider
	e.GetIDFn = func(_ context.Context, externalName string, _ map[string]any, _ map[string]any) (string, error) {
		if externalName == "" {
			return placeholder, nil
		}
		return externalName, nil
	}
	e.GetExternalNameFn = func(tfstate map[string]any) (string, error) {
		id := idString(tfstate["id"])
		if id == "" || id == placeholder {
			return "", errors.New("cannot find id in tfstate")
		}
		return id, nil
	}
	return e
}

// idString renders a Terraform id, which is a string or a number depending
// on the resource, as an external name.
func idString(id any) string {
	switch v := id.(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case int:
		return strconv.Itoa(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case json.Number:
		return v.String()
	}
	return ""
}

// idAsString renders the numeric Terraform id as a string in the observed
// state: upjet declares status.atProvider.id as a string for every resource,
// whatever the Terraform schema says. The opposite direction needs no
// conversion, as Terraform parses a number given as a string.
type idAsString struct{}

func (idAsString) Convert(params map[string]any, _ *config.Resource, mode config.Mode) (map[string]any, error) {
	if mode != config.FromTerraform {
		return params, nil
	}
	if id, ok := params["id"]; ok && id != nil {
		if s := idString(id); s != "" {
			params["id"] = s
		}
	}
	return params, nil
}

// ExternalNameConfigs contains all external name configurations for this
// provider. This map also acts as the include list.
var ExternalNameConfigs = map[string]config.ExternalName{
	"netbox_aggregate":                                     numericID,
	"netbox_asn":                                           numericID,
	"netbox_asn_range":                                     numericID,
	"netbox_available_asn":                                 numericID,
	"netbox_available_ip_address":                          numericID,
	"netbox_available_prefix":                              numericID,
	"netbox_available_vlan":                                numericID,
	"netbox_cable":                                         numericID,
	"netbox_cable_bundle":                                  numericID,
	"netbox_circuit":                                       numericID,
	"netbox_circuit_group":                                 numericID,
	"netbox_circuit_group_assignment":                      numericID,
	"netbox_circuit_provider":                              numericID,
	"netbox_circuit_provider_account":                      numericID,
	"netbox_circuit_provider_network":                      numericID,
	"netbox_circuit_termination":                           numericID,
	"netbox_circuit_type":                                  numericID,
	"netbox_cluster":                                       numericID,
	"netbox_cluster_group":                                 numericID,
	"netbox_cluster_type":                                  numericID,
	"netbox_config_context":                                numericID,
	"netbox_config_context_profile":                        numericID,
	"netbox_config_template":                               numericID,
	"netbox_console_port_template":                         numericID,
	"netbox_console_server_port_template":                  numericID,
	"netbox_contact":                                       numericID,
	"netbox_contact_assignment":                            numericID,
	"netbox_contact_group":                                 numericID,
	"netbox_contact_role":                                  numericID,
	"netbox_custom_field":                                  numericID,
	"netbox_custom_field_choice_set":                       numericID,
	"netbox_custom_link":                                   numericID,
	"netbox_data_source":                                   numericID,
	"netbox_device":                                        numericID,
	"netbox_device_bay":                                    numericID,
	"netbox_device_bay_template":                           numericID,
	"netbox_device_console_port":                           numericID,
	"netbox_device_console_server_port":                    numericID,
	"netbox_device_front_port":                             numericID,
	"netbox_device_interface":                              numericID,
	"netbox_device_interface_primary_mac_address":          companionID("0"),
	"netbox_device_module_bay":                             numericID,
	"netbox_device_oob_ip":                                 companionID("0"),
	"netbox_device_power_outlet":                           numericID,
	"netbox_device_power_port":                             numericID,
	"netbox_device_rear_port":                              numericID,
	"netbox_device_role":                                   numericID,
	"netbox_device_tag":                                    companionID("0/-"),
	"netbox_device_type":                                   numericID,
	"netbox_event_rule":                                    numericID,
	"netbox_export_template":                               numericID,
	"netbox_fhrp_group":                                    numericID,
	"netbox_fhrp_group_assignment":                         numericID,
	"netbox_front_port_template":                           numericID,
	"netbox_group":                                         numericID,
	"netbox_ike_policy":                                    numericID,
	"netbox_ike_proposal":                                  numericID,
	"netbox_interface_template":                            numericID,
	"netbox_inventory_item":                                numericID,
	"netbox_inventory_item_role":                           numericID,
	"netbox_inventory_item_template":                       numericID,
	"netbox_ip_address":                                    numericID,
	"netbox_ip_range":                                      numericID,
	"netbox_ipam_role":                                     numericID,
	"netbox_ipsec_policy":                                  numericID,
	"netbox_ipsec_profile":                                 numericID,
	"netbox_ipsec_proposal":                                numericID,
	"netbox_l2vpn":                                         numericID,
	"netbox_l2vpn_termination":                             numericID,
	"netbox_location":                                      numericID,
	"netbox_mac_address":                                   numericID,
	"netbox_manufacturer":                                  numericID,
	"netbox_module":                                        numericID,
	"netbox_module_bay_template":                           numericID,
	"netbox_module_type":                                   numericID,
	"netbox_module_type_profile":                           numericID,
	"netbox_notification_group":                            numericID,
	"netbox_owner":                                         numericID,
	"netbox_owner_group":                                   numericID,
	"netbox_permission":                                    numericID,
	"netbox_platform":                                      numericID,
	"netbox_power_feed":                                    numericID,
	"netbox_power_outlet_template":                         numericID,
	"netbox_power_panel":                                   numericID,
	"netbox_power_port_template":                           numericID,
	"netbox_prefix":                                        numericID,
	"netbox_primary_ip":                                    companionID("device/0"),
	"netbox_rack":                                          numericID,
	"netbox_rack_group":                                    numericID,
	"netbox_rack_reservation":                              numericID,
	"netbox_rack_role":                                     numericID,
	"netbox_rack_type":                                     numericID,
	"netbox_rear_port_template":                            numericID,
	"netbox_region":                                        numericID,
	"netbox_rir":                                           numericID,
	"netbox_route_target":                                  numericID,
	"netbox_service":                                       numericID,
	"netbox_service_template":                              numericID,
	"netbox_site":                                          numericID,
	"netbox_site_group":                                    numericID,
	"netbox_tag":                                           numericID,
	"netbox_tenant":                                        numericID,
	"netbox_tenant_group":                                  numericID,
	"netbox_token":                                         numericID,
	"netbox_user":                                          numericID,
	"netbox_virtual_chassis":                               numericID,
	"netbox_virtual_chassis_master":                        companionID("0"),
	"netbox_virtual_circuit":                               numericID,
	"netbox_virtual_circuit_termination":                   numericID,
	"netbox_virtual_circuit_type":                          numericID,
	"netbox_virtual_device_context":                        numericID,
	"netbox_virtual_disk":                                  numericID,
	"netbox_virtual_machine":                               numericID,
	"netbox_virtual_machine_interface":                     numericID,
	"netbox_virtual_machine_interface_primary_mac_address": companionID("0"),
	"netbox_virtual_machine_type":                          numericID,
	"netbox_vlan":                                          numericID,
	"netbox_vlan_group":                                    numericID,
	"netbox_vlan_translation_policy":                       numericID,
	"netbox_vlan_translation_rule":                         numericID,
	"netbox_vpn_tunnel":                                    numericID,
	"netbox_vpn_tunnel_group":                              numericID,
	"netbox_vpn_tunnel_termination":                        numericID,
	"netbox_vrf":                                           numericID,
	"netbox_webhook":                                       numericID,
	"netbox_wireless_lan":                                  numericID,
	"netbox_wireless_lan_group":                            numericID,
	"netbox_wireless_link":                                 numericID,
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
			r.TerraformConversions = append(r.TerraformConversions, idAsString{})
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
