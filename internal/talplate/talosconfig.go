package talplate

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"slices"
	"time"

	"gopkg.in/yaml.v3"
)

// renewBefore is how long before its end a client certificate is replaced.
const renewBefore = 30 * 24 * time.Hour

type talosConfig struct {
	Context  string `yaml:"context"`
	Contexts map[string]struct {
		Endpoints []string `yaml:"endpoints"`
		Nodes     []string `yaml:"nodes"`
		CA        string   `yaml:"ca"`
		Crt       string   `yaml:"crt"`
		Key       string   `yaml:"key"`
	} `yaml:"contexts"`
}

// sameTalosconfig reports whether the existing file can stay. Every "gen config"
// makes a new client certificate, so the file is replaced only when the CA, the
// endpoints or the nodes changed, or the certificate is about to end.
func sameTalosconfig(existing, fresh string) bool {
	read := func(path string) (talosConfig, bool) {
		var c talosConfig
		data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
		if err != nil || yaml.Unmarshal(data, &c) != nil {
			return c, false
		}
		_, ok := c.Contexts[c.Context]
		return c, ok
	}
	a, okA := read(existing)
	b, okB := read(fresh)
	if !okA || !okB || a.Context != b.Context || len(a.Contexts) != 1 {
		return false
	}
	x, y := a.Contexts[a.Context], b.Contexts[b.Context]
	if x.CA != y.CA || x.Key == "" || !slices.Equal(x.Endpoints, y.Endpoints) || !slices.Equal(x.Nodes, y.Nodes) {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(x.Crt)
	if err != nil {
		return false
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return false
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil || time.Until(cert.NotAfter) <= renewBefore {
		return false
	}
	info, err := os.Stat(existing)
	return err == nil && info.Mode().Perm()&0o077 == 0
}
