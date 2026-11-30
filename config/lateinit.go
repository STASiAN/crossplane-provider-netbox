package config

import (
	"sort"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// NoLateInitialization keeps the values NetBox computes for unset arguments
// out of spec.forProvider; they remain visible in status.atProvider.
//
// The Terraform provider gives an unset optional+computed argument a meaning
// of its own, which copying the computed value into the spec would destroy:
//
//   - aliases: site_id, location_id, ... and the scope_type/scope_id pair (or
//     the assigned object, termination and parent object ones) describe the
//     same assignment, as do deprecated arguments and their successors.
//     NetBox reports all of them, and setting more than one is rejected
//     ("Set either scope_type and scope_id or one of site_id, ..., not both");
//   - derived values: an unset slug follows the name;
//   - unmanaged values: unset custom_fields, or the asn_ids of a site, are
//     left to whoever else manages them.
func NoLateInitialization() config.ResourceOption {
	return func(r *config.Resource) {
		fields := optionalComputed("", r.TerraformResource.Schema)
		sort.Strings(fields)
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, fields...)
	}
}

// optionalComputed returns the Terraform paths of the optional+computed
// arguments in the schema, including those of nested objects.
func optionalComputed(prefix string, sch map[string]*schema.Schema) []string {
	var fields []string
	for name, s := range sch {
		path := prefix + name
		if s.Optional && s.Computed {
			fields = append(fields, path)
		}
		if nested, ok := s.Elem.(*schema.Resource); ok {
			fields = append(fields, optionalComputed(path+".", nested.Schema)...)
		}
	}
	return fields
}
