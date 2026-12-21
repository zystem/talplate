package talplate

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func lines(t *testing.T, path string) []string {
	t.Helper()
	return strings.Split(strings.TrimRight(read(t, path), "\n"), "\n")
}

// No message shows a secret: not the piece of a patch that talosctl quotes, not
// a value that a YAML error quotes, not a line of the secrets bundle.
func TestErrorsHideSecrets(t *testing.T) {
	const secret = "SuperSecret123"
	for name, c := range map[string]struct{ vars, patch, want string }{
		"misspelled key": {"", "machine:\n  registries:\n    config:\n      r.example:\n        auth:\n          pasword: " + secret + "\n", "pasword: " + masked},
		"wrong type":     {"", "machine:\n  install:\n    wipe: " + secret + "\n", masked},
		"list value":     {"", "machine:\n  nosuch:\n    - " + secret + "\n", "nosuch:"},
		"from vars":      {"vars: {registryPassword: " + secret + "}\n", "machine:\n  nosuch: \"{{ .Vars.registryPassword }}\"\n", "nosuch: " + masked},
		"template":       {"vars: {token: " + secret + "}\n", "{{ fail .Vars.token }}\n", masked},
	} {
		t.Run(name, func(t *testing.T) {
			inv := load(t, cluster(t, c.vars+"patches: [p.yaml]\n"+twoNodes, map[string]string{"p.yaml": c.patch}))
			gensecret(t, inv)
			_, err := generate(inv)
			if err == nil {
				t.Fatal("no error")
			}
			if strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v", err)
			}
		})
	}

	// An error while the inventory is read.
	dir := cluster(t, "vars: {pw: "+secret+"}\ntalosEndpoints: \"{{ .Vars.pw }}\"\n"+twoNodes, nil)
	_, err := Load(context.Background(), filepath.Join(dir, "talplate.yaml"))
	if err == nil || strings.Contains(err.Error(), "SuperSe") || !strings.Contains(err.Error(), masked) {
		t.Errorf("load: %v", err)
	}

	// The secrets bundle is secret even in clear text.
	inv := load(t, cluster(t, twoNodes, nil))
	gensecret(t, inv)
	inv.addSecrets([]byte(read(t, inv.Resolve(inv.SecretsFile))))
	var token string
	for _, l := range lines(t, inv.Resolve(inv.SecretsFile)) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "bootstraptoken: "); ok {
			token = v
		}
	}
	if token == "" {
		t.Fatal("no bootstrap token in the bundle")
	}
	if got := inv.redact(errors.New("oops " + token + " here")).Error(); got != "oops "+masked+" here" {
		t.Errorf("redact = %q", got)
	}
}

func TestMaskDecoding(t *testing.T) {
	in := "error decoding: unknown keys found during decoding:\nmachine:\n  a: hidden\n  list:\n    - hidden\n  text: |\n    hidden\n  empty:\n"
	want := "error decoding: unknown keys found during decoding:\nmachine:\n  a: <redacted>\n  list:\n    <redacted>\n  text: <redacted>\n    <redacted>\n  empty:\n"
	if got := maskDecoding(in); got != want {
		t.Errorf("got %q", got)
	}
	if got := maskDecoding("a: kept"); got != "a: kept" {
		t.Errorf("got %q", got)
	}
}

// Every written file is ignored by git, whatever .gitignore was there before.
func TestOutputIsAlwaysIgnored(t *testing.T) {
	dir := cluster(t, twoNodes, nil)
	inv := load(t, dir)
	gensecret(t, inv)
	out := filepath.Join(dir, "clusterconfig")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	// As talhelper writes it: names without a slash, and not all of ours.
	write(t, filepath.Join(out, ".gitignore"), "t-cp.yaml\n")
	write(t, filepath.Join(out, "t-cp.yaml"), "old: true\n")
	if _, err := generate(inv); err != nil {
		t.Fatal(err)
	}
	got := lines(t, filepath.Join(out, ".gitignore"))
	for _, want := range []string{"/t-cp.yaml", "/t-w.yaml", "/talosconfig", "/" + stateFile} {
		if !slices.Contains(got, want) {
			t.Errorf(".gitignore lacks %s: %q", want, got)
		}
	}
}

// A directory with files of the user keeps them, in git too.
func TestOutDirWithUserFiles(t *testing.T) {
	dir := cluster(t, "outDir: patches\n"+twoNodes, nil)
	inv := load(t, dir)
	gensecret(t, inv)
	patches := filepath.Join(dir, "patches")
	if err := os.Mkdir(patches, 0o750); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(patches, "mine.yaml"), "a: 1\n")
	for range 2 {
		if _, err := generate(inv); err != nil {
			t.Fatal(err)
		}
	}
	got := lines(t, filepath.Join(patches, ".gitignore"))
	if slices.Contains(got, "*") || !slices.Contains(got, "/t-w.yaml") {
		t.Errorf(".gitignore = %q", got)
	}
	write(t, filepath.Join(patches, "talosconfig"), "mine\n")
	other := load(t, cluster(t, "outDir: patches\n"+twoNodes, map[string]string{}))
	gensecret(t, other)
	taken := filepath.Join(other.Dir, "patches")
	if err := os.Mkdir(taken, 0o750); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(taken, "t-cp.yaml"), "mine\n")
	if _, err := generate(other); err == nil || read(t, filepath.Join(taken, "t-cp.yaml")) != "mine\n" {
		t.Errorf("a file of the user was replaced: %v", err)
	}
}

// apply and upgrade print nothing for configs that are older than their inputs.
func TestStaleConfigs(t *testing.T) {
	dir := cluster(t, `vars: ["@v.yaml"]
patches: [p.yaml]
nodes:
  - {name: cp, address: 192.0.2.11, role: controlplane, vars: ["@n.yaml"]}
`, map[string]string{
		"v.yaml": "a: 1\n",
		"n.yaml": "b: 1\n",
		"p.yaml": "machine:\n  install:\n    image: example.com/i:" + version + "\n",
	})
	var out bytes.Buffer
	commands := func() []error {
		inv := load(t, dir)
		out.Reset()
		return []error{
			ApplyCommands(inv, ApplyOptions{}, &out),
			UpgradeCommands(context.Background(), inv, UpgradeOptions{}, &out, &out),
		}
	}
	gensecret(t, load(t, dir))
	if _, err := generate(load(t, dir)); err != nil {
		t.Fatal(err)
	}
	for _, err := range commands() {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"talplate.yaml", "p.yaml", "v.yaml", "n.yaml", "secrets.yaml"} {
		path := filepath.Join(dir, file)
		before := read(t, path)
		write(t, path, before+"# changed\n")
		for _, err := range commands() {
			if err == nil || !strings.Contains(err.Error(), "are older than the inventory") || out.Len() != 0 {
				t.Errorf("%s changed: error %v, output %q", file, err, out.String())
			}
		}
		write(t, path, before)
	}
	for _, err := range commands() {
		if err != nil {
			t.Errorf("after the files were put back: %v", err)
		}
	}
}

// Secrets that overlap in a message leave no part of either behind (the longer one
// used to be cut first and the rest of the other stayed).
func TestRedactOverlappingSecrets(t *testing.T) {
	cases := []struct {
		name    string
		secrets []string
		message string
		want    string
	}{
		{"end of one is start of the other", []string{"abcdef", "defxyz"}, "bad abcdefxyz here", "bad " + masked + " here"},
		{"longer ones", []string{"abcdefgh", "defghijk"}, "bad abcdefghijk here", "bad " + masked + " here"},
		{"one inside another", []string{"abcdefghij", "defghi"}, "x abcdefghij y", "x " + masked + " y"},
		{"twice, and touching", []string{"abcdef", "ghijkl"}, "abcdefghijkl abcdef", masked + " " + masked},
		{"inside a quoted value", []string{"secret1234"}, "cannot decode !!str `my secret1234 value` into int", "cannot decode !!str " + masked + " into int"},
		{"across a quoted value", []string{"1234 `val"}, "cannot decode !!str `my secret1234 `value` here", "cannot decode !!str " + masked + "ue` here"},
	}
	for _, c := range cases {
		inv := &Inventory{secrets: map[string]bool{}}
		for _, s := range c.secrets {
			inv.secrets[s] = true
		}
		if got := inv.redact(errors.New(c.message)).Error(); got != c.want {
			t.Errorf("%s: redact(%q) = %q, want %q", c.name, c.message, got, c.want)
		}
	}
}
