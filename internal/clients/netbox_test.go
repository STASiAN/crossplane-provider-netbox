package clients

import (
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestProviderConfiguration(t *testing.T) {
	const pem = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	dir := t.TempDir()

	// Everything as strings, as a templated Secret would hold it.
	got, err := providerConfiguration(map[string]any{
		"server_url":                      "https://netbox.example.com",
		"api_token":                       "nbt_key.secret",
		"allow_insecure_https":            "true",
		"strip_trailing_slashes_from_url": "False",
		"skip_version_check":              " true ",
		"request_timeout":                 "30",
		"headers":                         `{"X-Forwarded-Proto": "https"}`,
		"default_tags":                    "crossplane, managed",
		"ca_cert_file":                    pem,
		"unknown":                         "ignored",
	}, dir)
	if err != nil {
		t.Fatal(err)
	}
	path, _ := got["ca_cert_file"].(string)
	if !strings.HasPrefix(path, dir) {
		t.Fatalf("CA certificate written to %q, want a file under %q", path, dir)
	}
	b, err := os.ReadFile(path) //nolint:gosec // test file
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != pem {
		t.Errorf("CA certificate file holds %q", b)
	}
	want := map[string]any{
		"server_url":                      "https://netbox.example.com",
		"api_token":                       "nbt_key.secret",
		"allow_insecure_https":            true,
		"strip_trailing_slashes_from_url": false,
		"skip_version_check":              true,
		"request_timeout":                 int64(30),
		"headers":                         map[string]any{"X-Forwarded-Proto": "https"},
		"default_tags":                    []any{"crossplane", "managed"},
		"ca_cert_file":                    path,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}

	// The same content maps to the same file.
	again, err := providerConfiguration(map[string]any{"ca_cert_file": pem}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if again["ca_cert_file"] != path {
		t.Errorf("got %v, want %s", again["ca_cert_file"], path)
	}

	// Native JSON types and a CA path are passed through.
	got, err = providerConfiguration(map[string]any{
		"allow_insecure_https": false,
		"request_timeout":      float64(15),
		"headers":              map[string]any{"X-Scope": "infra"},
		"default_tags":         []any{"crossplane"},
		"ca_cert_file":         "/etc/netbox/ca.crt",
	}, dir)
	if err != nil {
		t.Fatal(err)
	}
	want = map[string]any{
		"allow_insecure_https": false,
		"request_timeout":      int64(15),
		"headers":              map[string]any{"X-Scope": "infra"},
		"default_tags":         []any{"crossplane"},
		"ca_cert_file":         "/etc/netbox/ca.crt",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}
}

func TestProviderConfigurationRejectsInvalidValues(t *testing.T) {
	for name, creds := range map[string]map[string]any{
		"bool":             {"allow_insecure_https": "yes please"},
		"bool type":        {"skip_version_check": 1.0},
		"timeout":          {"request_timeout": "soon"},
		"fractional":       {"request_timeout": 1.5},
		"headers":          {"headers": "X-Scope=infra"},
		"header value":     {"headers": map[string]any{"X-Scope": 1.0}},
		"default tags":     {"default_tags": 7.0},
		"default tag type": {"default_tags": []any{true}},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := providerConfiguration(creds, t.TempDir()); err == nil {
				t.Errorf("got %v, want an error", got)
			}
		})
	}
}
