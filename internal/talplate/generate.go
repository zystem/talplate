package talplate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// missingSecrets says what to do without a secrets bundle. For an existing
// cluster a new bundle is the wrong answer, so it is named last.
func missingSecrets(path string) error {
	var found []string
	for _, pattern := range []string{"*secret*.yaml", "*secret*.yml"} {
		// An error of Glob only means a pattern that cannot match here.
		matches, _ := filepath.Glob(filepath.Join(filepath.Dir(path), pattern))
		for _, m := range matches {
			found = append(found, filepath.Base(m))
		}
	}
	var seen string
	if len(found) > 0 {
		seen = " (next to it: " + strings.Join(found, ", ") + ")"
	}
	return fmt.Errorf("%s does not exist%s\n"+
		"  existing cluster: set secretsFile to its secrets bundle,\n"+
		"    or take the secrets from a control plane config: talplate gensecret -from <file>\n"+
		"  new cluster only: talplate gensecret", path, seen)
}

// kubeletVersion reads the tag of the kubelet image of a base config, from
// machine.kubelet or from the KubeletConfig document.
func kubeletVersion(config []byte) string {
	dec := yaml.NewDecoder(bytes.NewReader(config))
	for {
		var doc struct {
			Kind    string `yaml:"kind"`
			Image   string `yaml:"image"`
			Machine struct {
				Kubelet struct {
					Image string `yaml:"image"`
				} `yaml:"kubelet"`
			} `yaml:"machine"`
		}
		if err := dec.Decode(&doc); err != nil {
			return "its default version"
		}
		image := doc.Machine.Kubelet.Image
		if doc.Kind == "KubeletConfig" {
			image = doc.Image
		}
		if i := strings.LastIndex(image, ":"); i >= 0 {
			return image[i+1:]
		}
	}
}

// DefaultOutDir is where the configs go, relative to the inventory.
const DefaultOutDir = "clusterconfig"

// OutDir returns the output directory: dir as given on the command line, or else
// outDir of the inventory, or clusterconfig next to it.
func (inv *Inventory) OutDir(dir string) (string, error) {
	if dir == "" {
		dir = inv.OutputDir
		if dir == "" {
			dir = DefaultOutDir
		}
		dir = inv.Resolve(dir)
	}
	return filepath.Abs(dir)
}

// header marks the .gitignore of a directory that talplate made for itself.
const header = "# Written by talplate: these files hold the secrets of the cluster."

// shared reports whether a directory has, or may have, files of the user: it
// holds the inventory, or it has content and talplate did not make it. There only
// the files of talplate may be ignored or replaced.
func (inv *Inventory) shared(dir string) (bool, error) {
	if rel, err := filepath.Rel(dir, inv.Path); err == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
		return true, nil
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if len(entries) == 0 {
		return false, nil
	}
	lines, err := ignored(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return false, err
	}
	return !slices.Contains(lines, header), nil
}

// listed reports whether a .gitignore names a file of its own directory.
func listed(lines []string, name string) bool {
	return slices.Contains(lines, "/"+name) || slices.Contains(lines, name)
}

// checkOwn refuses to replace a file in a directory with files of the user,
// unless .gitignore lists it as a generated one (talplate and talhelper do).
func checkOwn(dir string, names []string) error {
	lines, err := ignored(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return err
	}
	for _, name := range names {
		path := filepath.Join(dir, name)
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if !listed(lines, name) {
			return fmt.Errorf("%s was not written by talplate; it is not overwritten", path)
		}
	}
	return nil
}

// genBase runs "talosctl gen config" in the temporary folder and returns the
// folder with the base configs and the talosconfig.
func (inv *Inventory) genBase(ctx context.Context, tmp string, secrets []byte) (string, error) {
	secretsTmp := filepath.Join(tmp, "secrets.yaml")
	if err := os.WriteFile(secretsTmp, secrets, 0o600); err != nil {
		return "", err
	}
	base := filepath.Join(tmp, "base")
	args := []string{"gen", "config", inv.ClusterName, inv.Endpoint,
		"--with-secrets", secretsTmp,
		"--talos-version", inv.Contract(),
		"--with-docs=false", "--with-examples=false",
		"--output", base}
	if inv.KubernetesVersion != "" {
		args = append(args, "--kubernetes-version", strings.TrimPrefix(inv.KubernetesVersion, "v"))
	}
	if _, err := run(ctx, inv.TalosctlPath(), args...); err != nil {
		return "", err
	}
	return base, nil
}

// readBase reads the documents of the base config of each role. Without
// kubernetesVersion it also returns the version that talosctl chose: another
// talosctl chooses another one, so it is said before the configs are applied.
func (inv *Inventory) readBase(base string) (docs map[string]map[string]any, chosen string, err error) {
	if inv.KubernetesVersion == "" {
		data, err := os.ReadFile(filepath.Join(base, RoleControlPlane+".yaml")) //nolint:gosec // G304: a file that talosctl wrote in the program's own temporary folder
		if err != nil {
			return nil, "", err
		}
		chosen = kubeletVersion(data)
	}
	docs = map[string]map[string]any{}
	for _, role := range []string{RoleControlPlane, RoleWorker} {
		data, err := os.ReadFile(filepath.Join(base, role+".yaml")) //nolint:gosec // G304: a file that talosctl wrote in the program's own temporary folder
		if err != nil {
			return nil, "", err
		}
		if docs[role], err = baseDocs(data); err != nil {
			return nil, "", err
		}
	}
	return docs, chosen, nil
}

// setEndpoints writes the endpoints and the nodes into the talosconfig.
func (inv *Inventory) setEndpoints(ctx context.Context, talosctl, talosconfig string) error {
	var addresses []string
	for _, n := range inv.Nodes {
		if n.Role == RoleControlPlane {
			addresses = append(addresses, n.Address)
		}
	}
	for _, step := range [][]string{
		append([]string{"config", "endpoint"}, inv.Endpoints()...),
		append([]string{"config", "node"}, addresses...),
	} {
		if _, err := run(ctx, talosctl, append(step, "--talosconfig", talosconfig)...); err != nil {
			return err
		}
	}
	return nil
}

// Generate writes the machine config of every node and the talosconfig. Nothing
// is written unless every node renders, patches and validates.
func Generate(ctx context.Context, inv *Inventory, outDir string, log io.Writer) (err error) {
	defer func() { err = inv.redact(err) }()
	outDir, err = inv.OutDir(outDir)
	if err != nil {
		return err
	}
	secretsPath := inv.Resolve(inv.SecretsFile)
	if _, err := os.Stat(secretsPath); errors.Is(err, os.ErrNotExist) {
		return missingSecrets(secretsPath)
	}
	if err := inv.checkTalosctl(ctx, log); err != nil {
		return err
	}

	// Taken before the files are used: a change during the run makes it stale.
	sum, err := inv.inputSum()
	if err != nil {
		return err
	}

	// 0700; holds decrypted secrets and patches until the command ends.
	tmp, err := os.MkdirTemp("", "talplate-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	secrets, err := inv.readMaybeSops(ctx, secretsPath)
	if err != nil {
		return err
	}
	// The bundle is secret whether it is encrypted or not.
	inv.addSecrets(secrets)

	base, err := inv.genBase(ctx, tmp, secrets)
	if err != nil {
		return err
	}
	docs, chosen, err := inv.readBase(base)
	if err != nil {
		return err
	}
	talosctl := inv.TalosctlPath()
	var failed []error
	outputs := map[string]string{} // file name -> staged path
	var names []string
	for i, n := range inv.Nodes {
		staged, err := inv.buildNode(ctx, tmp, i, n, docs[n.Role])
		if err != nil {
			failed = append(failed, fmt.Errorf("node %s: %w", n.Name, err))
			continue
		}
		outputs[inv.FileName(n)] = staged
		names = append(names, inv.FileName(n))
	}
	if len(failed) > 0 {
		return fmt.Errorf("nothing was written:\n%w", errors.Join(failed...))
	}

	talosconfig := filepath.Join(base, "talosconfig")
	if err := inv.setEndpoints(ctx, talosctl, talosconfig); err != nil {
		return err
	}

	if err := inv.prepareOutDir(outDir, append(slices.Clone(names), "talosconfig", stateFile)); err != nil {
		return err
	}
	// No sum while the set is being replaced: a half-written set is not applied.
	if err := os.Remove(filepath.Join(outDir, stateFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, name := range names {
		if err := publish(outputs[name], filepath.Join(outDir, name)); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(log, "wrote %s\n", inv.display(filepath.Join(outDir, name)))
	}
	target := filepath.Join(outDir, "talosconfig")
	if sameTalosconfig(target, talosconfig) {
		_, _ = fmt.Fprintf(log, "kept  %s\n", inv.display(target))
	} else {
		if err := publish(talosconfig, target); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(log, "wrote %s\n", inv.display(target))
	}
	if err := writeState(outDir, sum); err != nil {
		return err
	}
	if err := inv.warnStale(outDir, names, log); err != nil {
		return err
	}
	if inv.KubernetesVersion == "" {
		_, _ = fmt.Fprintf(log, "kubernetesVersion is not set: talosctl %s chose %s\n", inv.TalosVersion, chosen)
	}
	// Last, so that it is not lost above the list of files.
	return inv.warnClear(secretsPath, log)
}

// buildNode renders the patches of a node, applies them to the base config of
// its role and validates the result.
func (inv *Inventory) buildNode(ctx context.Context, tmp string, index int, n Node, docs map[string]any) (string, error) {
	dir := filepath.Join(tmp, fmt.Sprintf("node-%d", index))
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", err
	}
	out := filepath.Join(dir, "config.yaml")
	vars := maps.Clone(inv.values)
	if vars == nil {
		vars = map[string]any{}
	}
	// The templates of a node's vars were rendered with the inventory.
	if err := inv.loadVars(ctx, vars, n.Vars, false); err != nil {
		return "", err
	}
	data := inv.templateData(n, vars, docs)
	args := []string{"machineconfig", "patch", filepath.Join(tmp, "base", n.Role+".yaml"), "--output", out}

	for i, file := range inv.PatchFiles(n) {
		text, err := inv.readMaybeSops(ctx, file)
		if err != nil {
			return "", err
		}
		rendered, err := Render(inv.display(file), text, data)
		if err != nil {
			return "", err
		}
		ok, err := hasContent(rendered)
		if err != nil {
			return "", fmt.Errorf("%s: %w", inv.display(file), err)
		}
		if !ok {
			continue
		}
		// The number keeps the names apart, the base name helps to read errors.
		staged := filepath.Join(dir, fmt.Sprintf("%02d-%s", i, filepath.Base(file)))
		if err := os.WriteFile(staged, rendered, 0o600); err != nil {
			return "", err
		}
		args = append(args, "--patch", "@"+staged)
	}

	// With no patch at all the base config is the result.
	if !slices.Contains(args, "--patch") {
		out = args[2]
	} else if _, err := run(ctx, inv.TalosctlPath(), args...); err != nil {
		return "", err
	}
	if _, err := run(ctx, inv.TalosctlPath(), "validate", "--config", out, "--mode", n.Mode, "--strict"); err != nil {
		return "", err
	}
	return out, nil
}

// prepareOutDir creates the directory and keeps every file that will be written
// out of git, before it is written. A directory of generated files only ignores
// all of itself; a shared one gets one line for each file.
func (inv *Inventory) prepareOutDir(dir string, names []string) error {
	shared, err := inv.shared(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file := filepath.Join(dir, ".gitignore")
	lines, err := ignored(file)
	if err != nil {
		return err
	}
	if shared {
		if err := checkOwn(dir, names); err != nil {
			return err
		}
	} else {
		if len(lines) == 0 {
			return ignore(file, header, "*")
		}
		if slices.Contains(lines, "*") {
			return nil
		}
	}
	var add []string
	for _, name := range names {
		add = append(add, "/"+name)
	}
	return ignore(file, add...)
}

// publish replaces dst with the content of src in one step, mode 0600.
func publish(src, dst string) error {
	data, err := os.ReadFile(src) //nolint:gosec // G304: a staged file in the program's own temporary folder
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(dst), ".talplate-*") // mode 0600
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }() // fails after the rename, which is fine
	_, err = f.Write(data)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), dst)
}

// warnStale names configs of nodes that are no longer in the inventory. They
// are not removed.
func (inv *Inventory) warnStale(dir string, written []string, log io.Writer) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	shared, err := inv.shared(dir)
	if err != nil {
		return err
	}
	var own []string
	if shared {
		// Only files that were listed as generated: the others are the user's.
		if own, err = ignored(filepath.Join(dir, ".gitignore")); err != nil {
			return err
		}
	}
	for _, e := range entries {
		name := e.Name()
		if shared && !listed(own, name) {
			continue
		}
		if strings.HasPrefix(name, inv.ClusterName+"-") && strings.HasSuffix(name, ".yaml") && !slices.Contains(written, name) {
			_, _ = fmt.Fprintf(log, "warning: %s is not a node of the inventory; it was left as it is\n", name)
		}
	}
	return nil
}
