package talplate

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The tests drive the real talosctl and sops. They fail, and are not skipped,
// when one of them is missing.
func talosctl(t *testing.T) string {
	t.Helper()
	path := os.Getenv("TALOSCTL")
	if path == "" {
		t.Fatal("set TALOSCTL to a talosctl v1.14.7 binary")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func tool(t *testing.T, name string) {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Fatalf("%s is needed by this test: %v", name, err)
	}
}

// version is the version of the talosctl under test, so that the same tests run
// against several releases. Without TALOSCTL the tests fail anyway.
var version = func() string {
	if path := os.Getenv("TALOSCTL"); path != "" {
		if v, err := talosctlVersion(context.Background(), path); err == nil {
			return v
		}
	}
	return "v1.14.7"
}()

// cluster writes an inventory with its patch files into a new directory.
func cluster(t *testing.T, extra string, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	inv := `schemaVersion: 1
clusterName: t
endpoint: https://192.0.2.10:6443
talosVersion: ` + version + `
kubernetesVersion: v1.37.1
talosctl: ` + talosctl(t) + `
secretsFile: secrets.yaml
` + extra
	if !strings.Contains(extra, "versionContract") {
		inv = oldFormat() + inv
	}
	write(t, filepath.Join(dir, "talplate.yaml"), inv)
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	return dir
}

const twoNodes = `nodes:
  - {name: cp, address: 192.0.2.11, role: controlplane}
  - {name: w, address: 192.0.2.12, role: worker}
`

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func load(t *testing.T, dir string) *Inventory {
	t.Helper()
	inv, err := Load(context.Background(), filepath.Join(dir, "talplate.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func gensecret(t *testing.T, inv *Inventory) {
	t.Helper()
	if err := GenSecret(context.Background(), inv, "", &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}

func generate(inv *Inventory) (string, error) {
	var log bytes.Buffer
	err := Generate(context.Background(), inv, "", &log)
	return log.String(), err
}

// document returns the document of a kind from a generated config; kind "" is
// the v1alpha1 document.
func document(t *testing.T, path, kind string) map[string]any {
	t.Helper()
	dec := yaml.NewDecoder(strings.NewReader(read(t, path)))
	for {
		var doc map[string]any
		if err := dec.Decode(&doc); err != nil {
			t.Fatalf("%s: no document %q: %v", path, kind, err)
		}
		if k, _ := doc["kind"].(string); k == kind {
			return doc
		}
	}
}

func labels(t *testing.T, dir, node string) map[string]any {
	t.Helper()
	doc := document(t, filepath.Join(dir, "clusterconfig", "t-"+node+".yaml"), "")
	machine, _ := doc["machine"].(map[string]any)
	l, _ := machine["nodeLabels"].(map[string]any)
	return l
}

func nodeLabels(body string) string {
	var indented strings.Builder
	for _, line := range strings.SplitAfter(body, "\n") {
		if line != "" {
			indented.WriteString("  " + line)
		}
	}
	return "machine:\n  nodeLabels:\n" + indented.String()
}

func TestOrderTemplatesAndEmptyPatches(t *testing.T) {
	dir := cluster(t, `vars: {a: cluster, b: cluster}
patches: [all.yaml, "@./only-workers.yaml"]
roles:
  worker: {patches: [role.yaml]}
nodes:
  - {name: cp, address: 192.0.2.11, role: controlplane}
  - {name: w, address: 192.0.2.12, role: worker, vars: {b: node}, patches: [node.yaml]}
`, map[string]string{
		"all.yaml": nodeLabels(`  x/order: all
  x/role: all
  x/all: all
  x/a: "{{ .Vars.a }}"
  x/b: "{{ .Vars.b }}"
  x/name: "{{ .Node.Name }}"
  x/talhelper: "{{ .ClusterConfig.ClusterName }}-{{ .MachineConfig.MachineType }}"
`),
		// Renders to nothing but a comment for the control plane.
		"only-workers.yaml": "# workers\n{{ if eq .MachineConfig.MachineType \"worker\" }}\n" + nodeLabels("  x/worker: \"yes\"\n") + "{{ end }}\n",
		"role.yaml":         nodeLabels("  x/order: role\n  x/role: role\n"),
		"node.yaml":         nodeLabels("  x/order: node\n"),
	})
	inv := load(t, dir)
	gensecret(t, inv)
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	for node, want := range map[string]map[string]any{
		"cp": {"x/order": "all", "x/role": "all", "x/all": "all", "x/a": "cluster", "x/b": "cluster",
			"x/name": "cp", "x/talhelper": "t-controlplane"},
		"w": {"x/order": "node", "x/role": "role", "x/all": "all", "x/a": "cluster", "x/b": "node",
			"x/name": "w", "x/talhelper": "t-worker", "x/worker": "yes"},
	} {
		got := labels(t, dir, node)
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s: label %s = %v, want %v", node, k, got[k], v)
			}
		}
		if _, ok := got["x/worker"]; ok != (node == "w") {
			t.Errorf("%s: x/worker present = %v", node, ok)
		}
	}
}

func TestNoPatches(t *testing.T) {
	dir := cluster(t, twoNodes, nil)
	inv := load(t, dir)
	gensecret(t, inv)
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	if doc := document(t, filepath.Join(dir, "clusterconfig", "t-w.yaml"), ""); doc["machine"].(map[string]any)["type"] != "worker" {
		t.Errorf("not a worker config: %v", doc["machine"])
	}
}

// An older version contract gives the format of that version: the oldest one has
// no documents, which every release writes on its own only before 1.12.
func TestVersionContract(t *testing.T) {
	dir := cluster(t, "versionContract: v1.6\npatches: [old.yaml]\n"+twoNodes, map[string]string{
		"old.yaml": "machine:\n  network:\n    hostname: old-style\n  nodeLabels:\n    x/a: b\n  install:\n    disk: /dev/sda\n",
	})
	inv := load(t, dir)
	gensecret(t, inv)
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "clusterconfig", "t-w.yaml")
	machine := document(t, path, "")["machine"].(map[string]any)
	if got := machine["network"].(map[string]any)["hostname"]; got != "old-style" {
		t.Errorf("hostname = %v", got)
	}
	if strings.Contains(read(t, path), "kind: HostnameConfig") {
		t.Error("a HostnameConfig document in a v1.6 config")
	}

	// Without the contract, a release with a hostname document refuses the old
	// field; an older release takes it.
	inv.VersionContract = ""
	_, err := generate(inv)
	if minor >= firstHostnameDocument {
		if err == nil || !strings.Contains(err.Error(), "already set in v1alpha1 config") {
			t.Errorf("error = %v", err)
		}
	} else if err != nil {
		t.Error(err)
	}
}

// Without kubernetesVersion talosctl chooses, and gen says what it chose; that
// is the version in the configs.
func TestKubernetesVersionIsOptional(t *testing.T) {
	const line = "kubernetesVersion is not set: talosctl "
	inv := load(t, cluster(t, twoNodes, nil))
	gensecret(t, inv)
	set, err := generate(inv)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(set, line) {
		t.Errorf("the line with the key set:\n%s", set)
	}

	inv.KubernetesVersion = ""
	log, err := generate(inv)
	if err != nil {
		t.Fatal(err)
	}
	want := line + version + " chose v"
	_, rest, ok := strings.Cut(log, want)
	if !ok {
		t.Fatalf("no %q in:\n%s", want, log)
	}
	chosen, _, _ := strings.Cut(rest, "\n")
	machine := document(t, filepath.Join(inv.Dir, "clusterconfig", "t-cp.yaml"), "")["machine"].(map[string]any)
	if kubelet, ok := machine["kubelet"].(map[string]any); ok {
		if image, _ := kubelet["image"].(string); !strings.HasSuffix(image, ":v"+chosen) {
			t.Errorf("chose v%s, but the kubelet image is %s", chosen, image)
		}
	} else {
		t.Fatal("no kubelet in the config")
	}
}

func TestSecondRunKeepsFilesAndModes(t *testing.T) {
	dir := cluster(t, twoNodes, nil)
	inv := load(t, dir)
	gensecret(t, inv)
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "clusterconfig")
	files := []string{"t-cp.yaml", "t-w.yaml", "talosconfig"}
	before := map[string]string{}
	for _, f := range files {
		before[f] = read(t, filepath.Join(out, f))
		info, err := os.Stat(filepath.Join(out, f))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s: mode %v", f, info.Mode().Perm())
		}
	}
	if info, err := os.Stat(out); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("output directory: %v %v", info.Mode().Perm(), err)
	}
	write(t, filepath.Join(out, "t-old.yaml"), "a: 1\n")
	log, err := generate(inv)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if read(t, filepath.Join(out, f)) != before[f] {
			t.Errorf("%s changed", f)
		}
	}
	if !slices.Contains(strings.Split(log, "\n"), "warning: t-old.yaml is not a node of the inventory; it was left as it is") {
		t.Errorf("no warning about the stale file:\n%s", log)
	}

	var c talosConfig
	if err := yaml.Unmarshal([]byte(before["talosconfig"]), &c); err != nil {
		t.Fatal(err)
	}
	if got := c.Contexts["t"]; !slices.Equal(got.Endpoints, []string{"192.0.2.11"}) || !slices.Equal(got.Nodes, []string{"192.0.2.11"}) {
		t.Errorf("endpoints %v, nodes %v", got.Endpoints, got.Nodes)
	}

	// New endpoints must reach the talosconfig.
	inv.TalosEndpoints = []string{"192.0.2.99"}
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(out, "talosconfig")) == before["talosconfig"] {
		t.Error("talosconfig was kept after the endpoints changed")
	}
}

func TestFailureWritesNothing(t *testing.T) {
	for name, c := range map[string]struct{ patch, want string }{
		"validation": {"machine:\n  network:\n    interfaces:\n      - interface: eth0\n        addresses: [nonsense]\n", "nonsense"},
		"missing":    {"a: {{ .Vars.nothing }}\n", `no entry for key "nothing"`},
		"talhelper":  {"a: {{ .MachineConfig.MachineNetwork }}\n", `no entry for key "MachineNetwork"`},
		"json patch": {"- {op: add, path: /a, value: 1}\n", "JSON patches are not supported"},
		"bad yaml":   {"a: [\n", "not valid YAML"},
		"unknown":    {"machine: {nosuchfield: 1}\n", "unknown keys"},
	} {
		t.Run(name, func(t *testing.T) {
			// Only the second node is wrong; the first must not be written either.
			dir := cluster(t, `nodes:
  - {name: cp, address: 192.0.2.11, role: controlplane}
  - {name: w, address: 192.0.2.12, role: worker, patches: [p.yaml]}
`, map[string]string{"p.yaml": c.patch})
			inv := load(t, dir)
			gensecret(t, inv)
			_, err := generate(inv)
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "node w:") {
				t.Fatalf("error = %v, want %q for node w", err, c.want)
			}
			if _, err := os.Stat(filepath.Join(dir, "clusterconfig")); !os.IsNotExist(err) {
				t.Errorf("the output directory exists: %v", err)
			}
		})
	}
}

func TestVersionMustMatch(t *testing.T) {
	inv := load(t, cluster(t, twoNodes, nil))
	gensecret(t, inv)
	inv.TalosVersion = "v1.14.99"
	if _, err := generate(inv); err == nil || !strings.Contains(err.Error(), "is "+version+", but talosVersion is v1.14.99") {
		t.Fatalf("error = %v", err)
	}
}

// A missing bundle names the files that may be meant, and offers a new bundle
// last.
func TestMissingSecretsMessage(t *testing.T) {
	inv := load(t, cluster(t, twoNodes, nil))
	_, err := generate(inv)
	if err == nil || strings.Contains(err.Error(), "next to it") {
		t.Fatalf("error = %v", err)
	}
	write(t, filepath.Join(inv.Dir, "talsecret.yml"), "a: 1\n")
	write(t, filepath.Join(inv.Dir, "secrets.sops.yaml"), "a: 1\n")
	_, err = generate(inv)
	if err == nil {
		t.Fatal("no error")
	}
	got := err.Error()
	if !strings.Contains(got, "(next to it: secrets.sops.yaml, talsecret.yml)") {
		t.Errorf("files not named:\n%s", got)
	}
	existing, fresh := strings.Index(got, "existing cluster:"), strings.Index(got, "new cluster only: talplate gensecret")
	if existing < 0 || fresh < existing {
		t.Errorf("order of the advice:\n%s", got)
	}
}

// A bundle in clear text is named with the way to encrypt it, by gensecret and
// by every gen.
func TestWarnsAboutClearSecrets(t *testing.T) {
	inv := load(t, cluster(t, twoNodes, nil))
	var log bytes.Buffer
	if err := GenSecret(context.Background(), inv, "", &log); err != nil {
		t.Fatal(err)
	}
	gen, err := generate(inv)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"gensecret": log.String(), "gen": gen} {
		if !strings.Contains(text, "is not encrypted and holds all keys") || !strings.Contains(text, "sops --encrypt --age") {
			t.Errorf("%s:\n%s", name, text)
		}
	}
}

func TestSecrets(t *testing.T) {
	inv := load(t, cluster(t, twoNodes, nil))
	if _, err := generate(inv); err == nil || !strings.Contains(err.Error(), "talplate gensecret") {
		t.Fatalf("gen without secrets: %v", err)
	}
	gensecret(t, inv)
	secrets := inv.Resolve(inv.SecretsFile)
	before := read(t, secrets)
	if err := GenSecret(context.Background(), inv, "", &bytes.Buffer{}); err == nil {
		t.Fatal("secrets were overwritten")
	}
	if read(t, secrets) != before {
		t.Fatal("secrets changed")
	}
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}

	// The secrets of an existing control plane give the same CA.
	cp := filepath.Join(inv.Dir, "clusterconfig", "t-cp.yaml")
	other := load(t, cluster(t, twoNodes, nil))
	if err := GenSecret(context.Background(), other, cp, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := generate(other); err != nil {
		t.Fatal(err)
	}
	ca := func(path string) any { return document(t, path, "")["machine"].(map[string]any)["ca"] }
	got := ca(filepath.Join(other.Dir, "clusterconfig", "t-cp.yaml"))
	if want := ca(cp); got.(map[string]any)["crt"] != want.(map[string]any)["crt"] {
		t.Error("the CA differs")
	}
}

// Everything outside "vars" is a template, above it and below it. Inside it a
// value sees what is declared before it.
func TestTemplatedInventory(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "from-file.yaml"), "octet: 10\nraw: \"{{ not a template }}\"\n")
	write(t, filepath.Join(dir, "talplate.yaml"), `schemaVersion: 1
clusterName: t
endpoint: https://{{ .Vars.vip }}:6443
talosVersion: v1.14.7
kubernetesVersion: v1.37.1
secretsFile: s.yaml
vars:
- "@from-file.yaml"
- network: "192.0.2"
  vip: "{{ .Vars.network }}.250"
# a comment inside the block
  list: ["{{ .Vars.network }}.1", plain]

  number: !!int "{{ add .Vars.octet 5 }}"
  flag: !!bool "{{ eq .Vars.network \"x\" }}"
  text: "{{ add .Vars.octet 1 }}"
talosEndpoints:
  - {{ .Vars.network }}.91
nodes:
{{- range $i, $ip := list 91 92 }}
  - name: n{{ $i }}
    address: {{ $.Vars.network }}.{{ $ip }}
    role: controlplane
    vars: {gw: "{{ $.Vars.network }}.1", mtu: {{ $.Vars.number }}}
{{- end }}
`)
	inv := load(t, dir)
	if inv.Endpoint != "https://192.0.2.250:6443" || !slices.Equal(inv.TalosEndpoints, []string{"192.0.2.91"}) {
		t.Errorf("endpoint %s, endpoints %v", inv.Endpoint, inv.TalosEndpoints)
	}
	if len(inv.Nodes) != 2 || inv.Nodes[1].Address != "192.0.2.92" {
		t.Fatalf("nodes %+v", inv.Nodes)
	}
	for key, want := range map[string]any{"number": 15, "flag": false, "text": "11", "raw": "{{ not a template }}"} {
		if got := inv.values[key]; got != want {
			t.Errorf("vars.%s = %#v, want %#v", key, got, want)
		}
	}
	if got, _ := inv.values["list"].([]any); len(got) != 2 || got[0] != "192.0.2.1" {
		t.Errorf("vars.list = %#v", inv.values["list"])
	}
	node := map[string]any{}
	if err := inv.loadVars(context.Background(), node, inv.Nodes[0].Vars, false); err != nil {
		t.Fatal(err)
	}
	if node["gw"] != "192.0.2.1" || node["mtu"] != 15 {
		t.Errorf("node vars %#v", node)
	}
}

func TestVarsFiles(t *testing.T) {
	dir := cluster(t, `vars:
  - "@./first.yaml"
  - {b: inline, c: inline}
  - second.yaml
patches: [p.yaml]
nodes:
  - {name: cp, address: 192.0.2.11, role: controlplane}
  - {name: w, address: 192.0.2.12, role: worker, vars: ["@node.yaml"]}
`, map[string]string{
		"first.yaml":  "a: first\nb: first\nnested: {deep: value}\n",
		"second.yaml": "c: second\n",
		"node.yaml":   "a: node\n",
		"p.yaml":      nodeLabels("  x/a: \"{{ .Vars.a }}\"\n  x/b: \"{{ .Vars.b }}\"\n  x/c: \"{{ .Vars.c }}\"\n  x/d: \"{{ .Vars.nested.deep }}\"\n"),
	})
	inv := load(t, dir)
	gensecret(t, inv)
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	for node, want := range map[string]map[string]any{
		"cp": {"x/a": "first", "x/b": "inline", "x/c": "second", "x/d": "value"},
		"w":  {"x/a": "node", "x/b": "inline", "x/c": "second", "x/d": "value"},
	} {
		got := labels(t, dir, node)
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s: label %s = %v, want %v", node, k, got[k], v)
			}
		}
	}

	// A bad file stops gen, and the message does not quote its content.
	for content, want := range map[string]string{
		"do-not-print\n":     "must hold one YAML mapping",
		"a: [do-not-print\n": "must hold one YAML mapping",
		"a: 1\n---\nb: 2\n":  "must hold one YAML mapping",
		"# only a comment\n": "must hold one YAML mapping",
	} {
		write(t, filepath.Join(dir, "second.yaml"), content)
		_, err := Load(context.Background(), filepath.Join(dir, "talplate.yaml"))
		if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "do-not-print") {
			t.Errorf("%q: error = %v", content, err)
		}
	}
	if err := os.Remove(filepath.Join(dir, "node.yaml")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "second.yaml"), "c: second\n")
	if _, err := generate(load(t, dir)); err == nil || !strings.Contains(err.Error(), "node w: vars:") {
		t.Errorf("missing file: error = %v", err)
	}
}

func TestSops(t *testing.T) {
	tool(t, "sops")
	tool(t, "age-keygen")
	key := filepath.Join(t.TempDir(), "key.txt")
	if out, err := exec.Command("age-keygen", "-o", key).CombinedOutput(); err != nil { //nolint:gosec // G204: a program with an argument list, never a shell
		t.Fatalf("%v: %s", err, out)
	}
	pub, err := exec.Command("age-keygen", "-y", key).Output() //nolint:gosec // G204: a program with an argument list, never a shell
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SOPS_AGE_KEY_FILE", key)

	dir := cluster(t, twoNodes+"patches: [p.sops.yaml, v.yaml]\nvars: [\"@values.yaml\"]\n", map[string]string{
		".sops.yaml":  "creation_rules:\n  - path_regex: (\\.sops|values)\\.yaml$\n    age: " + strings.TrimSpace(string(pub)) + "\n",
		"p.sops.yaml": nodeLabels("  x/secret: hidden-value\n"),
		// The name of an encrypted file does not matter, its content does.
		"values.yaml": "secrets:\n  password: hidden-var\n",
		"v.yaml":      nodeLabels("  x/var: \"{{ .Vars.secrets.password }}\"\n"),
	})
	encrypt := exec.Command("sops", "--encrypt", "--in-place", "p.sops.yaml")
	encrypt.Dir = dir
	if out, err := encrypt.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	encrypt = exec.Command("sops", "--encrypt", "--in-place", "values.yaml")
	encrypt.Dir = dir
	if out, err := encrypt.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	// gensecret runs from another directory and must still find .sops.yaml.
	inv := load(t, dir)
	inv.SecretsFile = "secrets.sops.yaml"
	var made bytes.Buffer
	if err := GenSecret(context.Background(), inv, "", &made); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(made.String(), "is not encrypted and holds") {
		t.Errorf("a warning for an encrypted bundle:\n%s", made.String())
	}
	if !isSops([]byte(read(t, filepath.Join(dir, "secrets.sops.yaml")))) {
		t.Fatal("the secrets are not encrypted")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".talplate-*")); len(left) > 0 {
		t.Errorf("temporary files left: %v", left)
	}
	if log, err := generate(inv); err != nil {
		t.Fatal(err)
	} else if strings.Contains(log, "is not encrypted and holds") {
		t.Errorf("a warning for an encrypted bundle:\n%s", log)
	}
	if got := labels(t, dir, "w")["x/secret"]; got != "hidden-value" {
		t.Errorf("x/secret = %v", got)
	}
	if got := labels(t, dir, "w")["x/var"]; got != "hidden-var" {
		t.Errorf("x/var = %v", got)
	}
}

func TestApplyCommands(t *testing.T) {
	// Workers come after control planes whatever the order of the inventory.
	inv := load(t, cluster(t, `nodes:
  - {name: w, address: 192.0.2.12, role: worker}
  - {name: cp, address: 192.0.2.11, role: controlplane}
`, nil))
	var out bytes.Buffer
	if err := ApplyCommands(inv, ApplyOptions{}, &out); err == nil {
		t.Fatal("no error before gen")
	}
	gensecret(t, inv)
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	if err := ApplyCommands(inv, ApplyOptions{}, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "--nodes 192.0.2.11 ") || !strings.Contains(lines[1], "--nodes 192.0.2.12 ") {
		t.Errorf("commands:\n%s", out.String())
	}
	if err := ApplyCommands(inv, ApplyOptions{Nodes: []string{"nobody"}}, &out); err == nil {
		t.Error("no error for an unknown node")
	}
}

// The image comes from the generated config, in both forms of it.
func TestUpgradeCommands(t *testing.T) {
	image := "factory.talos.dev/metal-installer/abc:" + version
	for name, c := range map[string]struct{ contract, patch string }{
		"old form": {"", "machine:\n  install:\n    image: " + image + "\n"},
	} {
		t.Run(name, func(t *testing.T) {
			inv := load(t, cluster(t, c.contract+`patches: [p.yaml]
nodes:
  - {name: w, address: 192.0.2.12, role: worker}
  - {name: cp, address: 192.0.2.11, role: controlplane}
`, map[string]string{"p.yaml": c.patch}))
			var out bytes.Buffer
			upgrade := func(nodes ...string) error {
				out.Reset()
				return UpgradeCommands(context.Background(), inv, UpgradeOptions{Nodes: nodes}, &out, &bytes.Buffer{})
			}
			if err := upgrade(); err == nil || !strings.Contains(err.Error(), `run "talplate gen" first`) {
				t.Fatalf("before gen: %v", err)
			}
			gensecret(t, inv)
			if _, err := generate(inv); err != nil {
				t.Fatal(err)
			}
			if err := upgrade(); err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSpace(out.String()), "\n")
			if len(lines) != 2 || !strings.HasSuffix(lines[0], " upgrade --nodes 192.0.2.11 --image "+image) ||
				!strings.HasSuffix(lines[1], " upgrade --nodes 192.0.2.12 --image "+image) {
				t.Errorf("commands:\n%s", out.String())
			}
			if err := upgrade("w"); err != nil || strings.Count(out.String(), "\n") != 1 {
				t.Errorf("one node: %v\n%s", err, out.String())
			}
			if err := upgrade("nobody"); err == nil {
				t.Error("no error for an unknown node")
			}
		})
	}

	// An image of another version prints nothing.
	inv := load(t, cluster(t, "patches: [p.yaml]\n"+twoNodes, map[string]string{
		"p.yaml": "machine:\n  install:\n    image: example.com/installer:v1.5.0\n",
	}))
	gensecret(t, inv)
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := UpgradeCommands(context.Background(), inv, UpgradeOptions{}, &out, &out)
	if err == nil || !strings.Contains(err.Error(), "is not of talosVersion") || out.Len() != 0 {
		t.Errorf("error = %v, output %q", err, out.String())
	}
}

func TestLoadErrors(t *testing.T) {
	good := `schemaVersion: 1
clusterName: t
endpoint: https://192.0.2.10:6443
talosVersion: v1.14.7
kubernetesVersion: v1.37.1
secretsFile: s.yaml
nodes:
  - {name: cp, address: 192.0.2.11, role: controlplane}
`
	for name, c := range map[string]struct{ old, new, want string }{
		"unknown key": {"clusterName: t", "clusterName: t\nclustername: u", "field clustername not found"},
		"schema":      {"schemaVersion: 1", "schemaVersion: 2", "schemaVersion must be 1"},
		"old talos":   {"v1.14.7", "v1.5.5", "needs v1.6 or later"},
		"version":     {"v1.14.7", "1.14.7", "must look like v1.14.7"},
		"endpoint":    {"https://", "http://", "must start with https://"},
		"path name":   {"name: cp", "name: ../cp", "name may hold only"},
		"role":        {"role: controlplane", "role: master", "role must be controlplane or worker"},
		"no cp":       {"role: controlplane", "role: worker", "at least one control plane"},
		"mode":        {"role: controlplane", "role: controlplane, mode: vm", "mode must be metal"},
		"twice":       {"controlplane}", "controlplane}\n  - {name: CP, address: 192.0.2.12, role: worker}", "used twice"},
		"required":    {"secretsFile: s.yaml\n", "", "secretsFile is required"},
		"contract":    {"nodes:", "versionContract: 1.11\nnodes:", "must look like v1.11"},
		"vars scalar": {"nodes:", "vars: x\nnodes:", "vars must be a mapping"},
		"vars item":   {"nodes:", "vars: [[a]]\nnodes:", "vars must be a mapping"},
		"same addr":   {"controlplane}", "controlplane}\n  - {name: w, address: 192.0.2.11, role: worker}", "is also the address of node cp"},
		"kube":        {"v1.37.1", "latest", "must look like v1.37.1"},
		"new format":  {"nodes:", "versionContract: v1.99\nnodes:", "is newer than talosVersion"},
		"role key":    {"nodes:", "roles: {master: {}}\nnodes:", `unknown role "master"`},
		"vars twice":  {"nodes:", "vars: {a: 1}\nvars: {b: 1}\nnodes:", "vars is declared twice"},
		"quoted key":  {"nodes:", "\"vars\": {a: 1}\nnodes:", "write vars as a key of its own"},
		"unknown var": {"192.0.2.11", "\"{{ .Vars.nothing }}\"", `no entry for key "nothing"`},
		"later var":   {"nodes:", "vars: {a: \"{{ .Vars.b }}\", b: x}\nnodes:", `no entry for key "b"`},
		"bad int":     {"nodes:", "vars: {a: !!int \"{{ print 1 }}x\"}\nnodes:", "is not a whole number"},
		"bad bool":    {"nodes:", "vars: {a: !!bool \"{{ print 1 }}\"}\nnodes:", "is not true or false"},
		"other tag":   {"nodes:", "vars: {a: !!float \"{{ print 1 }}\"}\nnodes:", "cannot have the tag"},
		"unquoted":    {"nodes:", "vars:\n  a: {{ .Vars.b }}\nnodes:", "templates in it need quotes"},
		"two docs":    {"nodes:", "---\nnodes:", "must be one YAML document"},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "talplate.yaml")
			write(t, path, strings.Replace(good, c.old, c.new, 1))
			_, err := Load(context.Background(), path)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want %q", err, c.want)
			}
		})
	}
}

// outDir may be the directory of the inventory: then each generated file is
// listed in .gitignore, and files of the user are neither ignored nor replaced.
func TestOutDirWithInventory(t *testing.T) {
	dir := cluster(t, "outDir: .\n"+twoNodes, map[string]string{".gitignore": "keep-me"})
	inv := load(t, dir)
	gensecret(t, inv)
	write(t, filepath.Join(dir, "t-notes.yaml"), "mine: 1\n")
	log, err := generate(inv)
	if err != nil {
		t.Fatal(err)
	}
	want := "keep-me\n/t-cp.yaml\n/t-w.yaml\n/talosconfig\n/.talplate.sum\n"
	if got := read(t, filepath.Join(dir, ".gitignore")); got != want {
		t.Errorf(".gitignore = %q", got)
	}
	if strings.Contains(log, "t-notes.yaml") {
		t.Errorf("a warning about a file of the user:\n%s", log)
	}
	// A second run adds nothing, and a removed node is named.
	inv.Nodes = inv.Nodes[:1]
	if log, err = generate(inv); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(dir, ".gitignore")) != want {
		t.Error(".gitignore changed")
	}
	if !slices.Contains(strings.Split(log, "\n"), "warning: t-w.yaml is not a node of the inventory; it was left as it is") {
		t.Errorf("no warning:\n%s", log)
	}

	// A file that talplate did not write stays.
	other := cluster(t, "outDir: .\n"+twoNodes, map[string]string{"t-w.yaml": "mine: 1\n"})
	inv = load(t, other)
	gensecret(t, inv)
	if _, err := generate(inv); err == nil || !strings.Contains(err.Error(), "was not written by talplate") {
		t.Fatalf("error = %v", err)
	}
	if read(t, filepath.Join(other, "t-w.yaml")) != "mine: 1\n" {
		t.Error("the file of the user changed")
	}
	if _, err := os.Stat(filepath.Join(other, "t-cp.yaml")); !os.IsNotExist(err) {
		t.Errorf("something was written: %v", err)
	}
}

func TestOutDir(t *testing.T) {
	inv := &Inventory{Path: "/a/b/talplate.yaml", Dir: "/a/b"}
	for _, c := range []struct{ key, flag, want string }{
		{"", "", "/a/b/clusterconfig"},
		{"out", "", "/a/b/out"},
		{".", "", "/a/b"},
		{"/x", "", "/x"},
		{"out", "/y", "/y"},
	} {
		inv.OutputDir = c.key
		if got, err := inv.OutDir(c.flag); err != nil || got != c.want {
			t.Errorf("outDir %q, -o %q: %s, %v", c.key, c.flag, got, err)
		}
	}
}

func TestQuote(t *testing.T) {
	for in, want := range map[string]string{"a/b.yaml": "a/b.yaml", "a b": "'a b'", "a'b": `'a'\''b'`, "": "''"} {
		if got := quote(in); got != want {
			t.Errorf("quote(%q) = %s, want %s", in, got, want)
		}
	}
}
