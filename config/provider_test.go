package config

import (
	"context"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

func TestProviderConfiguresEveryResource(t *testing.T) {
	if len(kindMap) != len(ExternalNameConfigs) {
		t.Fatalf("kindMap has %d entries, ExternalNameConfigs %d", len(kindMap), len(ExternalNameConfigs))
	}
	for name, pc := range map[string]func() map[string]string{
		"cluster": func() map[string]string {
			return kinds(GetProvider().Resources)
		},
		"namespaced": func() map[string]string {
			return kinds(GetProviderNamespaced().Resources)
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := pc()
			if len(got) != len(ExternalNameConfigs) {
				t.Fatalf("got %d resources, want %d", len(got), len(ExternalNameConfigs))
			}
			for tf, kind := range kindMap {
				if got[tf] != kind {
					t.Errorf("%s: got kind %q, want %q", tf, got[tf], kind)
				}
			}
		})
	}
}

// All resources share one API group, so the kinds must be unique and must not
// shadow the provider's own configuration kinds.
func TestKindsAreUnique(t *testing.T) {
	seen := map[string]string{
		"ProviderConfig":        "the provider",
		"ProviderConfigUsage":   "the provider",
		"ClusterProviderConfig": "the provider",
		"StoreConfig":           "the provider",
	}
	for tf, kind := range kindMap {
		if other, ok := seen[kind]; ok {
			t.Errorf("kind %q of %s is already used by %s", kind, tf, other)
		}
		seen[kind] = tf
	}
}

func TestReferences(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	cases := map[string]map[string]string{
		"netbox_site": {
			"tenant_id": "netbox_tenant",
			"region_id": "netbox_region",
			"group_id":  "netbox_site_group",
			"asn_ids":   "netbox_asn",
			"owner_id":  "netbox_owner",
		},
		"netbox_tenant": {
			"group_id": "netbox_tenant_group",
		},
		"netbox_prefix": {
			"site_id":   "netbox_site",
			"vrf_id":    "netbox_vrf",
			"vlan_id":   "netbox_vlan",
			"role_id":   "netbox_ipam_role",
			"tenant_id": "netbox_tenant",
		},
		"netbox_vlan": {
			"group_id":      "netbox_vlan_group",
			"role_id":       "netbox_ipam_role",
			"qinq_svlan_id": "netbox_vlan",
		},
		"netbox_ip_address": {
			"device_interface_id":          "netbox_device_interface",
			"virtual_machine_interface_id": "netbox_virtual_machine_interface",
			"nat_inside_id":                "netbox_ip_address",
		},
		"netbox_device": {
			"device_type_id": "netbox_device_type",
			"role_id":        "netbox_device_role",
			"site_id":        "netbox_site",
			"rack_id":        "netbox_rack",
		},
		"netbox_virtual_machine": {
			"role_id":    "netbox_device_role",
			"cluster_id": "netbox_cluster",
		},
		"netbox_device_interface": {
			"device_id":               "netbox_device",
			"bridge_id":               "netbox_device_interface",
			"lag_device_interface_id": "netbox_device_interface",
			"tagged_vlan_ids":         "netbox_vlan",
		},
		"netbox_region": {
			"parent_region_id": "netbox_region",
		},
		"netbox_user": {
			"group_ids": "netbox_group",
		},
		"netbox_contact": {
			"group_ids": "netbox_contact_group",
		},
		"netbox_primary_ip": {
			"device_id":          "netbox_device",
			"virtual_machine_id": "netbox_virtual_machine",
			"ip_address_id":      "netbox_ip_address",
		},
	}
	for res, want := range cases {
		r, ok := resources[res]
		if !ok {
			t.Fatalf("resource %s is not configured", res)
		}
		for arg, target := range want {
			if got := r.References[arg].TerraformName; got != target {
				t.Errorf("%s.%s: got reference to %q, want %q", res, arg, got, target)
			}
		}
	}

	// Arguments that must stay plain values: polymorphic ids, ids that are
	// not NetBox ids, deprecated aliases and read-only attributes.
	for res, args := range map[string][]string{
		"netbox_prefix":          {"scope_id"},
		"netbox_ip_address":      {"assigned_object_id", "nat_inside_address_id"},
		"netbox_fhrp_group":      {"group_id"},
		"netbox_vpn_tunnel":      {"tunnel_id", "tunnel_group_id"},
		"netbox_available_asn":   {"rir_id"},
		"netbox_virtual_chassis": {"master_id"},
		"netbox_rack":            {"facility_id"},
	} {
		for _, arg := range args {
			if ref, ok := resources[res].References[arg]; ok {
				t.Errorf("%s.%s must not be a reference, got one to %q", res, arg, ref.TerraformName)
			}
		}
	}
}

// Every reference must point to a generated resource and sit on an argument
// that holds numeric NetBox ids.
func TestReferenceTargetsExist(t *testing.T) {
	resources := GetProvider().Resources
	for name, r := range resources {
		for arg, ref := range r.References {
			if _, ok := resources[ref.TerraformName]; !ok {
				t.Errorf("%s.%s refers to %q, which is not a resource", name, arg, ref.TerraformName)
			}
			if _, ok := r.TerraformResource.Schema[arg]; !ok {
				t.Errorf("%s.%s is not an argument", name, arg)
			}
		}
	}
	for res, args := range resourceReferenceMap {
		r, ok := resources[res]
		if !ok {
			t.Errorf("resourceReferenceMap lists %q, which is not a resource", res)
			continue
		}
		for arg := range args {
			if _, ok := r.References[arg]; !ok {
				t.Errorf("%s.%s is listed in resourceReferenceMap but got no reference", res, arg)
			}
		}
	}
}

func TestExternalName(t *testing.T) {
	ctx := context.Background()
	cases := map[string]struct {
		resource    string
		placeholder string
		state       any
		want        string
	}{
		"numeric id read as int64":   {"netbox_tag", "0", int64(12), "12"},
		"numeric id read as float64": {"netbox_site", "0", float64(7), "7"},
		"device tag":                 {"netbox_device_tag", "0/-", "3/core", "3/core"},
		"primary ip":                 {"netbox_primary_ip", "device/0", "vm/5", "vm/5"},
		"oob ip":                     {"netbox_device_oob_ip", "0", "9", "9"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := ExternalNameConfigs[tc.resource]
			// Not created yet: a well-formed id that cannot exist.
			id, err := e.GetIDFn(ctx, "", nil, nil)
			if err != nil || id != tc.placeholder {
				t.Errorf("GetIDFn(\"\") = %q, %v, want %q", id, err, tc.placeholder)
			}
			if _, err := e.GetExternalNameFn(map[string]any{"id": tc.placeholder}); err == nil {
				t.Error("the placeholder must not become the external name")
			}
			got, err := e.GetExternalNameFn(map[string]any{"id": tc.state})
			if err != nil || got != tc.want {
				t.Errorf("GetExternalNameFn(%v) = %q, %v, want %q", tc.state, got, err, tc.want)
			}
			id, err = e.GetIDFn(ctx, got, nil, nil)
			if err != nil || id != tc.want {
				t.Errorf("GetIDFn(%q) = %q, %v", got, id, err)
			}
		})
	}
	if _, err := numericID.GetExternalNameFn(map[string]any{}); err == nil {
		t.Error("a state without an id must not yield an external name")
	}
}

// Unset optional+computed arguments have a meaning of their own in the
// Terraform provider and must not be copied from the observed state.
func TestNoLateInitialization(t *testing.T) {
	resources := GetProvider().Resources
	for res, fields := range map[string][]string{
		"netbox_prefix":     {"site_id", "scope_id", "scope_type", "status", "custom_fields"},
		"netbox_ip_address": {"device_interface_id", "assigned_object_id", "nat_inside_address_id"},
		"netbox_site":       {"asn_ids", "slug"},
		"netbox_cable":      {"a_side.ids", "b_side.object_type"},
	} {
		ignored := map[string]bool{}
		for _, f := range resources[res].LateInitializer.IgnoredFields {
			ignored[f] = true
		}
		for _, f := range fields {
			if !ignored[f] {
				t.Errorf("%s.%s is late-initialized", res, f)
			}
		}
	}
}

func kinds(resources map[string]*ujconfig.Resource) map[string]string {
	m := make(map[string]string, len(resources))
	for name, r := range resources {
		m[name] = r.Kind
	}
	return m
}
