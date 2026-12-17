// Package talplate generates Talos machine configs from an inventory and patch
// templates. All knowledge of the Talos config schema stays in talosctl.
package talplate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// oldestMinor is the oldest supported Talos 1.x: the releases from 1.6 on take
// every talosctl command and flag that talplate uses.
const oldestMinor = 6

const (
	RoleControlPlane = "controlplane"
	RoleWorker       = "worker"
)

// Inventory is the content of talplate.yaml. See docs/reference.md.
type Inventory struct {
	SchemaVersion     int             `yaml:"schemaVersion"`
	ClusterName       string          `yaml:"clusterName"`
	Endpoint          string          `yaml:"endpoint"`
	TalosEndpoints    []string        `yaml:"talosEndpoints"`
	TalosVersion      string          `yaml:"talosVersion"`
	VersionContract   string          `yaml:"versionContract"`
	KubernetesVersion string          `yaml:"kubernetesVersion"`
	Talosctl          string          `yaml:"talosctl"`
	SecretsFile       string          `yaml:"secretsFile"`
	OutputDir         string          `yaml:"outDir"`
	Vars              Vars            `yaml:"vars"`
	Patches           []string        `yaml:"patches"`
	Roles             map[string]Role `yaml:"roles"`
	Nodes             []Node          `yaml:"nodes"`

	// Path is the inventory file, Dir its directory. Relative paths start there.
	Path string `yaml:"-"`
	Dir  string `yaml:"-"`

	// values is "vars" with its files read and its templates rendered.
	values map[string]any
	// varsFiles are the files that "vars" of the cluster reads.
	varsFiles []string
	// secrets are strings that no message may show.
	secrets map[string]bool
	// found is the talosctl chosen when the inventory names none.
	found string
}

// Role holds what all nodes of one role share.
type Role struct {
	Patches []string `yaml:"patches"`
}

// Node is one machine.
type Node struct {
	Name    string   `yaml:"name"`
	Address string   `yaml:"address"`
	Role    string   `yaml:"role"`
	Mode    string   `yaml:"mode"`
	Vars    Vars     `yaml:"vars"`
	Patches []string `yaml:"patches"`
}

var (
	// Names become parts of file names, so no path separators and no leading dot.
	nameRe    = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`)
	versionRe = regexp.MustCompile(`^v(\d+)\.(\d+)\.\d+(-[0-9A-Za-z.-]+)?$`)
	// A version contract names a minor version; a patch number is accepted.
	contractRe = regexp.MustCompile(`^v(\d+)\.(\d+)(\.\d+)?$`)
	kubeRe     = regexp.MustCompile(`^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
)

// Load reads and checks an inventory file. "vars" is read first; the rest of the
// file is a template that sees them as .Vars.
func Load(ctx context.Context, path string) (result *Inventory, err error) {
	var inv *Inventory
	defer func() {
		if err != nil && inv != nil {
			err = inv.redact(err)
		}
	}()
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	inv = &Inventory{Path: abs, Dir: filepath.Dir(abs), values: map[string]any{}}

	block, rest, err := splitVars(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var head struct {
		Vars Vars `yaml:"vars"`
	}
	if err := yaml.Unmarshal(block, &head); err != nil {
		return nil, fmt.Errorf("%s: the vars block (templates in it need quotes): %w", path, err)
	}
	for _, src := range head.Vars {
		if src.Values != nil && unquoted(src.Values) {
			return nil, fmt.Errorf("%s: the vars block (templates in it need quotes): line %d", path, src.Values.Line)
		}
	}
	for _, src := range head.Vars {
		if src.File != "" {
			inv.varsFiles = append(inv.varsFiles, src.File)
		}
	}
	if err := inv.loadVars(ctx, inv.values, head.Vars, true); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	inv.addSecretsByName(inv.values)
	rendered, err := Render(filepath.Base(path), rest, map[string]any{"Vars": inv.values})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	dec := yaml.NewDecoder(bytes.NewReader(rendered))
	dec.KnownFields(true)
	// A file that holds only vars leaves nothing here; check names what is missing.
	if err := dec.Decode(inv); errors.Is(err, io.EOF) {
		if len(block) == 0 {
			return nil, fmt.Errorf("%s: the inventory is empty", path)
		}
	} else if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: the inventory must be one YAML document", path)
	}
	if inv.Vars != nil {
		return nil, fmt.Errorf("%s: write vars as a key of its own at the start of a line", path)
	}
	if err := inv.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return inv, nil
}

func (inv *Inventory) check() error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if inv.SchemaVersion != 1 {
		add("schemaVersion must be 1")
	}
	for _, f := range []struct{ name, value string }{
		{"clusterName", inv.ClusterName},
		{"endpoint", inv.Endpoint},
		{"talosVersion", inv.TalosVersion},
		{"secretsFile", inv.SecretsFile},
	} {
		if f.value == "" {
			add("%s is required", f.name)
		}
	}
	if inv.ClusterName != "" && !nameRe.MatchString(inv.ClusterName) {
		add("clusterName %q: only letters, digits, '.', '_' and '-'", inv.ClusterName)
	}
	if inv.Endpoint != "" && !strings.HasPrefix(inv.Endpoint, "https://") {
		add("endpoint %q must start with https://", inv.Endpoint)
	}
	inv.checkVersions(add)
	for role := range inv.Roles {
		if role != RoleControlPlane && role != RoleWorker {
			add("roles: unknown role %q (controlplane or worker)", role)
		}
	}
	inv.checkNodes(add)
	return errors.Join(errs...)
}

// checkVersions checks talosVersion, versionContract and kubernetesVersion.
func (inv *Inventory) checkVersions(add func(string, ...any)) {
	if v := inv.TalosVersion; v != "" {
		m := versionRe.FindStringSubmatch(v)
		if m == nil {
			add("talosVersion %q must look like v1.14.7", v)
		} else {
			major, _ := strconv.Atoi(m[1])
			minor, _ := strconv.Atoi(m[2])
			if major < 1 || (major == 1 && minor < oldestMinor) {
				add("talosVersion %s is not supported: talplate needs v1.%d or later", v, oldestMinor)
			}
		}
	}
	if v := inv.VersionContract; v != "" {
		if m := contractRe.FindStringSubmatch(v); m == nil {
			add("versionContract %q must look like v1.11", v)
		} else if t := versionRe.FindStringSubmatch(inv.TalosVersion); t != nil && newer(m[1], m[2], t[1], t[2]) {
			add("versionContract %s is newer than talosVersion %s", v, inv.TalosVersion)
		}
	}
	if v := inv.KubernetesVersion; v != "" && !kubeRe.MatchString(v) {
		add("kubernetesVersion %q must look like v1.37.1", v)
	}
}

// checkNodes checks the nodes one by one, and that there is a control plane.
func (inv *Inventory) checkNodes(add func(string, ...any)) {
	if len(inv.Nodes) == 0 {
		add("nodes: at least one node is required")
	}
	seen := map[string]bool{}
	addresses := map[string]string{}
	controlPlanes := 0
	for i := range inv.Nodes {
		n := &inv.Nodes[i]
		where := fmt.Sprintf("nodes[%d]", i)
		if n.Name == "" {
			add("%s: name is required", where)
		} else {
			where = "node " + n.Name
			if !nameRe.MatchString(n.Name) {
				add("%s: name may hold only letters, digits, '.', '_' and '-'", where)
			}
			// Case is folded so that two files cannot collide on any file system.
			if seen[strings.ToLower(n.Name)] {
				add("%s: the name is used twice", where)
			}
			seen[strings.ToLower(n.Name)] = true
		}
		if n.Address == "" {
			add("%s: address is required", where)
		} else if other, ok := addresses[strings.ToLower(n.Address)]; ok {
			add("%s: the address %s is also the address of %s", where, n.Address, other)
		} else {
			addresses[strings.ToLower(n.Address)] = where
		}
		switch n.Role {
		case RoleControlPlane:
			controlPlanes++
		case RoleWorker:
		default:
			add("%s: role must be controlplane or worker, not %q", where, n.Role)
		}
		switch n.Mode {
		case "":
			n.Mode = "metal"
		case "metal", "cloud", "container":
		default:
			add("%s: mode must be metal, cloud or container, not %q", where, n.Mode)
		}
	}
	if len(inv.Nodes) > 0 && controlPlanes == 0 {
		add("nodes: at least one control plane is required")
	}
}

// newer reports whether major.minor a is after major.minor b.
func newer(aMajor, aMinor, bMajor, bMinor string) bool {
	num := func(s string) int { n, _ := strconv.Atoi(s); return n }
	if num(aMajor) != num(bMajor) {
		return num(aMajor) > num(bMajor)
	}
	return num(aMinor) > num(bMinor)
}

// Contract is the Talos version whose config format and defaults are generated:
// versionContract, or else talosVersion. A cluster keeps the format it was made
// with when its nodes are upgraded.
func (inv *Inventory) Contract() string {
	if inv.VersionContract != "" {
		return inv.VersionContract
	}
	return inv.TalosVersion
}

// Resolve returns a path from the inventory as an absolute path.
func (inv *Inventory) Resolve(p string) string {
	p = strings.TrimPrefix(p, "@") // talhelper writes "@./file.yaml"
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(inv.Dir, p)
}

// Endpoints returns the Talos API endpoints: talosEndpoints, or else the
// addresses of the control planes.
func (inv *Inventory) Endpoints() []string {
	if len(inv.TalosEndpoints) > 0 {
		return inv.TalosEndpoints
	}
	var out []string
	for _, n := range inv.Nodes {
		if n.Role == RoleControlPlane {
			out = append(out, n.Address)
		}
	}
	return out
}

// PatchFiles returns the patches of a node in the order they are applied:
// cluster, role, node. The later one wins.
func (inv *Inventory) PatchFiles(n Node) []string {
	var out []string
	for _, list := range [][]string{inv.Patches, inv.Roles[n.Role].Patches, n.Patches} {
		for _, p := range list {
			out = append(out, inv.Resolve(p))
		}
	}
	return out
}

// FileName is the name of the machine config of a node.
func (inv *Inventory) FileName(n Node) string {
	return inv.ClusterName + "-" + n.Name + ".yaml"
}
