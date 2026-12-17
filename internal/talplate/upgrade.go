package talplate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// installerImage reads the installer image of a generated machine config: from
// UnattendedInstallConfig, or from machine.install in the older form.
func installerImage(path string) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("%w; run \"talplate gen\" first", err)
	} else if err != nil {
		return "", err
	}
	var legacy string
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc struct {
			Kind      string `yaml:"kind"`
			Installer struct {
				Image string `yaml:"image"`
			} `yaml:"installer"`
			Machine struct {
				Install struct {
					Image string `yaml:"image"`
				} `yaml:"install"`
			} `yaml:"machine"`
		}
		if err := dec.Decode(&doc); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			// The error of the decoder may quote the file, which holds keys.
			return "", fmt.Errorf("%s: cannot read the config; run \"talplate gen\" again", path)
		}
		if doc.Kind == "UnattendedInstallConfig" && doc.Installer.Image != "" {
			return doc.Installer.Image, nil
		}
		if doc.Machine.Install.Image != "" {
			legacy = doc.Machine.Install.Image
		}
	}
	if legacy == "" {
		return "", fmt.Errorf("%s has no installer image", path)
	}
	return legacy, nil
}

// UpgradeOptions choose what UpgradeCommands prints.
type UpgradeOptions struct {
	OutDir string
	Nodes  []string // all nodes when empty
}

// UpgradeCommands prints the talosctl commands that upgrade the nodes to the
// installer image of their generated config, control planes first. It runs no
// command on a node. A talosctl of talosVersion is downloaded when needed.
func UpgradeCommands(ctx context.Context, inv *Inventory, opt UpgradeOptions, out, log io.Writer) error {
	dir, err := inv.OutDir(opt.OutDir)
	if err != nil {
		return err
	}
	nodes, err := inv.selectNodes(opt.Nodes)
	if err != nil {
		return err
	}
	if err := inv.checkTalosctl(ctx, log); err != nil {
		return err
	}
	if err := inv.checkFresh(dir); err != nil {
		return err
	}
	var lines []string
	for _, n := range nodes {
		image, err := installerImage(filepath.Join(dir, inv.FileName(n)))
		if err != nil {
			return err
		}
		// An image of another version would not be the upgrade that was asked for.
		if name, _, _ := strings.Cut(image, "@"); !strings.HasSuffix(name, ":"+inv.TalosVersion) {
			return fmt.Errorf("node %s: the installer image %s is not of talosVersion %s; change the patch and run \"talplate gen\"", n.Name, image, inv.TalosVersion)
		}
		args := []string{inv.talosctlCommand(), "--talosconfig", inv.display(filepath.Join(dir, "talosconfig")),
			"upgrade", "--nodes", n.Address, "--image", image}
		lines = append(lines, commandLine(args))
	}
	for _, l := range lines {
		_, _ = fmt.Fprintln(out, l)
	}
	return nil
}

// selectNodes returns the named nodes, or all, control planes first.
func (inv *Inventory) selectNodes(names []string) ([]Node, error) {
	for _, name := range names {
		if !slices.ContainsFunc(inv.Nodes, func(n Node) bool { return n.Name == name }) {
			return nil, fmt.Errorf("no node %q in the inventory", name)
		}
	}
	var out []Node
	for _, role := range []string{RoleControlPlane, RoleWorker} {
		for _, n := range inv.Nodes {
			if n.Role == role && (len(names) == 0 || slices.Contains(names, n.Name)) {
				out = append(out, n)
			}
		}
	}
	return out, nil
}

// commandLine quotes the words of a command for a shell.
func commandLine(args []string) string {
	words := make([]string, len(args))
	for i, a := range args {
		words[i] = quote(a)
	}
	return strings.Join(words, " ")
}
