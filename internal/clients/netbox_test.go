package clients

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// testCACertificate returns a self-signed CA certificate in PEM.
func testCACertificate(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "netbox test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestProviderConfiguration(t *testing.T) {
	pem := testCACertificate(t)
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

	// Native JSON types are passed through.
	got, err = providerConfiguration(map[string]any{
		"allow_insecure_https": false,
		"request_timeout":      float64(15),
		"headers":              map[string]any{"X-Scope": "infra"},
		"default_tags":         []any{"crossplane"},
	}, dir)
	if err != nil {
		t.Fatal(err)
	}
	want = map[string]any{
		"allow_insecure_https": false,
		"request_timeout":      int64(15),
		"headers":              map[string]any{"X-Scope": "infra"},
		"default_tags":         []any{"crossplane"},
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
		"timeout too low":  {"request_timeout": "1"},
		"timeout zero":     {"request_timeout": 0.0},
		"timeout negative": {"request_timeout": -30.0},
		"timeout too high": {"request_timeout": 601.0},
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

func TestProviderConfigurationRequestTimeoutBounds(t *testing.T) {
	for _, n := range []float64{minRequestTimeout, maxRequestTimeout} {
		got, err := providerConfiguration(map[string]any{"request_timeout": n}, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if got["request_timeout"] != int64(n) {
			t.Errorf("got %v, want %v", got["request_timeout"], n)
		}
	}
}

func TestProviderConfigurationRejectsCACertificate(t *testing.T) {
	valid := testCACertificate(t)
	for name, ca := range map[string]string{
		"device path": "/dev/zero",
		"file path":   "/etc/netbox/ca.crt",
		"garbage":     "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n",
		"private key": "-----BEGIN PRIVATE KEY-----\nMIIB\n-----END PRIVATE KEY-----\n",
		"too large":   valid + strings.Repeat("#", maxCACertificateSize),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			got, err := providerConfiguration(map[string]any{"ca_cert_file": ca}, dir)
			if err == nil {
				t.Fatalf("got %v, want an error", got)
			}
			// The value comes from a Secret and must not leak into conditions.
			if strings.Contains(err.Error(), strings.TrimSpace(ca)) {
				t.Errorf("the error holds the value: %.80s", err)
			}
			if files, _ := os.ReadDir(dir); len(files) != 0 {
				t.Errorf("%d files written, want none", len(files))
			}
		})
	}
}
