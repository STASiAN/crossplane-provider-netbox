package clients

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	tfprovider "github.com/STASiAN/crossplane-provider-netbox/third_party/terraform-provider-netbox"

	clusterv1beta1 "github.com/STASiAN/crossplane-provider-netbox/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/STASiAN/crossplane-provider-netbox/apis/namespaced/v1beta1"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal netbox credentials as JSON"
	errWriteCACertificate   = "cannot write the CA certificate to a file"
	errFmtCredential        = "invalid value for %q in the netbox credentials"

	// NetBox Terraform provider configuration attribute names.
	keyServerURL                   = "server_url"
	keyAPIToken                    = "api_token"
	keyAllowInsecureHTTPS          = "allow_insecure_https"
	keyHeaders                     = "headers"
	keyStripTrailingSlashesFromURL = "strip_trailing_slashes_from_url"
	keyRequestTimeout              = "request_timeout"
	keyCACertFile                  = "ca_cert_file"
	keyDefaultTags                 = "default_tags"
	keySkipVersionCheck            = "skip_version_check"

	pemPrefix = "-----BEGIN"

	// maxCACertificateSize bounds the CA bundle: it is written to the pod's
	// disk and read back whole by the Terraform provider.
	maxCACertificateSize = 1 << 20

	// The Terraform provider's client stores the timeout in a process-wide
	// variable (go-openapi's DefaultTimeout), so the value of one
	// ProviderConfig applies to the requests of all of them. The bounds keep
	// a single ProviderConfig from making every request time out or hang.
	minRequestTimeout = 5
	maxRequestTimeout = 600
)

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}
		creds := map[string]any{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		ps.Configuration, err = providerConfiguration(creds, os.TempDir())
		if err != nil {
			return ps, err
		}
		// A fresh instance per setup: upjet configures it with this
		// ProviderConfig's credentials.
		ps.FrameworkProvider = tfprovider.New(providerVersion)()
		return ps, nil
	}
}

// providerConfiguration maps the credentials to the NetBox Terraform provider
// configuration. `server_url` and `api_token` are required by the provider at
// connection time. Values may be given as strings, which is what templating a
// Secret tends to produce: booleans and the timeout are parsed, `headers`
// accepts a JSON object and `default_tags` a comma-separated list. The
// provider reads `ca_cert_file` from a file, so its PEM content is written to
// a file under dir first. A path is rejected: the credentials would otherwise
// choose which file of the pod the provider reads into memory.
func providerConfiguration(creds map[string]any, dir string) (map[string]any, error) { //nolint:gocyclo // one short branch per attribute type
	cfg := map[string]any{}
	for _, k := range []string{keyServerURL, keyAPIToken} {
		if v, ok := creds[k]; ok {
			cfg[k] = v
		}
	}
	for _, k := range []string{keyAllowInsecureHTTPS, keyStripTrailingSlashesFromURL, keySkipVersionCheck} {
		v, ok := creds[k]
		if !ok || v == nil {
			continue
		}
		b, err := toBool(v)
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, k)
		}
		cfg[k] = b
	}
	if v, ok := creds[keyRequestTimeout]; ok && v != nil {
		n, err := toInt(v)
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, keyRequestTimeout)
		}
		if n < minRequestTimeout || n > maxRequestTimeout {
			return nil, errors.Wrapf(errors.Errorf("expected a number of seconds between %d and %d, got %d", minRequestTimeout, maxRequestTimeout, n), errFmtCredential, keyRequestTimeout)
		}
		cfg[keyRequestTimeout] = n
	}
	if v, ok := creds[keyHeaders]; ok && v != nil {
		h, err := toStringMap(v)
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, keyHeaders)
		}
		cfg[keyHeaders] = h
	}
	if v, ok := creds[keyDefaultTags]; ok && v != nil {
		t, err := toStringList(v)
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, keyDefaultTags)
		}
		cfg[keyDefaultTags] = t
	}
	if v, ok := creds[keyCACertFile].(string); ok && v != "" {
		// The value is left out of the errors: it comes from a Secret.
		if err := validateCACertificate(v); err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, keyCACertFile)
		}
		path, err := writeCACertificate(v, dir)
		if err != nil {
			return nil, errors.Wrap(err, errWriteCACertificate)
		}
		cfg[keyCACertFile] = path
	}
	return cfg, nil
}

func toBool(v any) (bool, error) {
	switch b := v.(type) {
	case bool:
		return b, nil
	case string:
		return strconv.ParseBool(strings.ToLower(strings.TrimSpace(b)))
	}
	return false, errors.Errorf("expected a boolean, got %T", v)
}

func toInt(v any) (int64, error) {
	switch n := v.(type) {
	case float64:
		if n != float64(int64(n)) {
			return 0, errors.Errorf("expected a whole number, got %v", n)
		}
		return int64(n), nil
	case string:
		return strconv.ParseInt(strings.TrimSpace(n), 10, 64)
	}
	return 0, errors.Errorf("expected a number, got %T", v)
}

func toStringMap(v any) (map[string]any, error) {
	if s, ok := v.(string); ok {
		var m map[string]any
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			return nil, errors.Wrap(err, "expected a JSON object")
		}
		v = m
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.Errorf("expected an object, got %T", v)
	}
	out := make(map[string]any, len(m))
	for k, e := range m {
		s, ok := e.(string)
		if !ok {
			return nil, errors.Errorf("expected a string for %q, got %T", k, e)
		}
		out[k] = s
	}
	return out, nil
}

func toStringList(v any) ([]any, error) {
	out := []any{}
	switch l := v.(type) {
	case string:
		for _, e := range strings.Split(l, ",") {
			if e = strings.TrimSpace(e); e != "" {
				out = append(out, e)
			}
		}
	case []any:
		for _, e := range l {
			s, ok := e.(string)
			if !ok {
				return nil, errors.Errorf("expected a list of strings, got an element of type %T", e)
			}
			out = append(out, s)
		}
	default:
		return nil, errors.Errorf("expected a list, got %T", v)
	}
	return out, nil
}

// validateCACertificate accepts only PEM content holding at least one
// certificate, of a bounded size.
func validateCACertificate(pem string) error {
	if !strings.HasPrefix(strings.TrimSpace(pem), pemPrefix) {
		return errors.New("expected PEM-encoded certificates, a file path is not supported")
	}
	if len(pem) > maxCACertificateSize {
		return errors.Errorf("expected at most %d bytes of PEM-encoded certificates, got %d", maxCACertificateSize, len(pem))
	}
	if !x509.NewCertPool().AppendCertsFromPEM([]byte(pem)) {
		return errors.New("expected PEM-encoded certificates, found no valid certificate")
	}
	return nil
}

// writeCACertificate writes the PEM content to a file named after its digest,
// so ProviderConfigs with different CAs do not overwrite each other's file.
func writeCACertificate(pem, dir string) (string, error) {
	sum := sha256.Sum256([]byte(pem))
	path := filepath.Join(dir, "netbox-ca-"+hex.EncodeToString(sum[:])+".pem")
	if b, err := os.ReadFile(path); err == nil && string(b) == pem { //nolint:gosec // the path is built from a digest
		return path, nil
	}
	tmp, err := os.CreateTemp(dir, "netbox-ca-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // removed after the rename anyway
	if _, err := tmp.WriteString(pem); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return path, os.Rename(tmp.Name(), path)
}

func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var mSpec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &mSpec)
	return &mSpec, err
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case resource.LegacyManaged: //nolint:staticcheck // still handling cluster-scoped behavior
		return resolveLegacy(ctx, crClient, managed)
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, client client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // still handling cluster-scoped behavior
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(client, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New(" is not an Object")
	}

	// Namespace will be ignored if the PC is a cluster-scoped type
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		if err := checkNamespacedSource(pcSpec.Credentials.Source); err != nil {
			return nil, err
		}
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
