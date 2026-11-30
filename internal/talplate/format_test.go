package talplate

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// minor is the minor version of the talosctl under test.
var minor = func() int {
	n, _ := strconv.Atoi(strings.Split(version, ".")[1])
	return n
}()

// The config format changed twice: 1.12 added a HostnameConfig document, 1.14
// moved most settings into documents of their own.
const (
	firstHostnameDocument = 12
	firstManyDocuments    = 14
)

// oldFormat is the inventory line that gives the single-document format with any
// talosctl, so that the tests of talplate itself can use the same patches on
// every release. Releases before 1.14 take the old fields without it.
func oldFormat() string {
	if minor >= firstManyDocuments {
		return "versionContract: v1.11\n"
	}
	return ""
}

// Every release runs every case; what is expected depends on the release.
func TestFormatOfEachRelease(t *testing.T) {
	const image = "factory.talos.dev/metal-installer/abc:"
	for name, c := range map[string]struct {
		since int // the first minor that takes the patch
		patch string
		kind  string
	}{
		"hostname document": {firstHostnameDocument, "apiVersion: v1alpha1\nkind: HostnameConfig\nauto: \"off\"\nhostname: x\n", "HostnameConfig"},
		"node document":     {firstManyDocuments, "apiVersion: v1alpha1\nkind: KubeNodeConfig\nlabels:\n  x/a: b\n", "KubeNodeConfig"},
		"install document":  {firstManyDocuments, "apiVersion: v1alpha1\nkind: UnattendedInstallConfig\nprovisioning:\n  diskSelector:\n    match: disk.dev_path == \"/dev/sda\"\ninstaller:\n  image: " + image + version + "\n", "UnattendedInstallConfig"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := cluster(t, "versionContract: \"\"\npatches: [p.yaml]\n"+twoNodes, map[string]string{"p.yaml": c.patch})
			inv := load(t, dir)
			gensecret(t, inv)
			_, err := generate(inv)
			if minor < c.since {
				if err == nil || !strings.Contains(err.Error(), "not registered") {
					t.Fatalf("%s should not know %s: %v", version, c.kind, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "clusterconfig", "t-w.yaml")
			document(t, path, c.kind)
			if c.kind == "UnattendedInstallConfig" {
				got, err := installerImage(path)
				if err != nil || got != image+version {
					t.Errorf("installer image %q, %v", got, err)
				}
			}
		})
	}

	// What a template sees of the base config.
	t.Run("docs of the base", func(t *testing.T) {
		dir := cluster(t, "versionContract: \"\"\npatches: [p.yaml]\n"+twoNodes, map[string]string{
			"p.yaml": "machine:\n  nodeLabels:\n    x/auto: '{{ if hasKey .Docs \"HostnameConfig\" }}{{ .Docs.HostnameConfig.auto }}{{ else }}none{{ end }}'\n",
		})
		inv := load(t, dir)
		gensecret(t, inv)
		_, err := generate(inv)
		// From 1.14 on the labels belong to a document, and the old field is refused.
		if minor >= firstManyDocuments {
			if err == nil || !strings.Contains(err.Error(), "already set in v1alpha1 config") {
				t.Fatalf("error = %v", err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		want := "none"
		if minor >= firstHostnameDocument {
			want = "stable"
		}
		if got := labels(t, dir, "w")["x/auto"]; got != want {
			t.Errorf("auto = %v, want %s", got, want)
		}
	})
}
