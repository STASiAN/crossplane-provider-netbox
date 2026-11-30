// Package tfnetbox exposes the vendored e-breuninger/netbox Terraform
// provider, whose upstream code lives under internal/, to the rest of this
// module. Regenerate the vendored sources with hack/sync-tf-provider.sh.
package tfnetbox

import (
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"

	nbprovider "github.com/STASiAN/crossplane-provider-netbox/third_party/terraform-provider-netbox/internal/provider"
)

// New returns a constructor of the NetBox Terraform Plugin Framework
// provider.
func New(version string) func() fwprovider.Provider {
	return nbprovider.New(version)
}
