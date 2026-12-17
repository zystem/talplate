package talplate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// run executes a program and returns its standard output. The error holds what
// the program wrote to standard error.
func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return runIn(ctx, "", name, args...)
}

// runIn is run in a working directory; "" is the current one.
func runIn(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: a program with an argument list, never a shell
	cmd.Dir = dir
	// After a cancel, do not wait for ever for a grandchild that holds a pipe.
	cmd.WaitDelay = 5 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		what := filepath.Base(name)
		if len(args) > 0 {
			what += " " + args[0]
		}
		return nil, fmt.Errorf("%s: %w: %s", what, err, maskDecoding(strings.TrimSpace(stderr.String())))
	}
	return stdout.Bytes(), nil
}

// TalosctlPath is the talosctl of the inventory: a path (relative to the
// inventory) or a name that is looked up in PATH. When the inventory names none
// it is the one that findTalosctl or download chose.
func (inv *Inventory) TalosctlPath() string {
	switch {
	case inv.Talosctl == "" && inv.found != "":
		return inv.found
	case inv.Talosctl == "":
		return "talosctl"
	case strings.ContainsRune(inv.Talosctl, '/'):
		return inv.Resolve(inv.Talosctl)
	}
	return inv.Talosctl
}

var tagRe = regexp.MustCompile(`(?m)^\s*Tag:\s*(\S+)\s*$`)

// talosctlVersion asks a talosctl for its version.
func talosctlVersion(ctx context.Context, path string) (string, error) {
	out, err := run(ctx, path, "version", "--client")
	if err != nil {
		return "", err
	}
	m := tagRe.FindSubmatch(out)
	if m == nil {
		return "", fmt.Errorf("cannot read the version of %s", path)
	}
	return string(m[1]), nil
}

// checkTalosctl requires the talosctl to be of exactly talosVersion, and
// downloads it when the inventory names none and none is there.
func (inv *Inventory) checkTalosctl(ctx context.Context, log io.Writer) error {
	if !inv.findTalosctl(ctx) {
		if err := inv.download(ctx, log); err != nil {
			return err
		}
	}
	// A file next to the inventory is checked before it is run: it may have been
	// changed, or have come with the directory.
	if inv.Talosctl == "" && inv.TalosctlPath() == inv.localTalosctl() {
		if err := inv.verifyLocal(ctx); err != nil {
			return err
		}
	}
	v, err := talosctlVersion(ctx, inv.TalosctlPath())
	if err != nil {
		return err
	}
	if v != inv.TalosVersion {
		return fmt.Errorf("%s is %s, but talosVersion is %s", inv.TalosctlPath(), v, inv.TalosVersion)
	}
	return nil
}

// isSops reports whether a file was encrypted by sops. The file may be a
// template that is not YAML before rendering; then it is not a sops file.
func isSops(data []byte) bool {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc map[string]any
		if err := dec.Decode(&doc); err != nil {
			// io.EOF, or not YAML.
			return false
		}
		if meta, ok := doc["sops"].(map[string]any); ok {
			if _, ok := meta["mac"]; ok {
				return true
			}
		}
	}
}

// readMaybeSops returns the content of a file, decrypted if sops wrote it. What
// came out of an encrypted file is remembered as secret.
func (inv *Inventory) readMaybeSops(ctx context.Context, path string) ([]byte, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil {
		return nil, err
	}
	if !isSops(data) {
		return data, nil
	}
	out, err := run(ctx, "sops", "--decrypt", path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	inv.addSecrets(out)
	return out, nil
}

// warnClear advises to encrypt a secrets bundle that is not encrypted. talplate
// knows an encrypted file by its content, so the name may stay.
func (inv *Inventory) warnClear(path string, log io.Writer) error {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil || isSops(data) {
		return err
	}
	file := quote(inv.display(path))
	_, _ = fmt.Fprintf(log, "warning: %s is not encrypted and holds all keys of the cluster; encrypt it with sops:\n"+
		"  sops --encrypt --age <your age public key> --in-place %s\n"+
		"  (without --age when a .sops.yaml has a rule for the file)\n", inv.display(path), file)
	return nil
}

// GenSecret creates the secrets bundle. It never overwrites one. If the file
// name contains ".sops." the bundle is encrypted with sops before it gets its
// final name. fromControlPlane takes the secrets of an existing cluster.
func GenSecret(ctx context.Context, inv *Inventory, fromControlPlane string, log io.Writer) error {
	target := inv.Resolve(inv.SecretsFile)
	if _, err := os.Lstat(target); err == nil {
		return fmt.Errorf("%s exists; talplate does not overwrite secrets", target)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := inv.checkTalosctl(ctx, log); err != nil {
		return err
	}
	// The temporary directory is next to the target and the file keeps its base
	// name, so that the path rules of .sops.yaml match it.
	tmp, err := os.MkdirTemp(filepath.Dir(target), ".talplate-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	file := filepath.Join(tmp, filepath.Base(target))

	args := []string{"gen", "secrets", "--output-file", file, "--talos-version", inv.Contract()}
	if fromControlPlane != "" {
		args = append(args, "--from-controlplane-config", fromControlPlane)
	}
	if _, err := run(ctx, inv.TalosctlPath(), args...); err != nil {
		return err
	}
	if err := os.Chmod(file, 0o600); err != nil {
		return err
	}
	encrypted := strings.Contains(filepath.Base(target), ".sops.")
	if encrypted {
		// sops looks for .sops.yaml from its working directory upwards.
		if _, err := runIn(ctx, inv.Dir, "sops", "--encrypt", "--in-place", file); err != nil {
			return err
		}
	}
	// Link fails if the target appeared in the meantime.
	if err := os.Link(file, target); err != nil {
		return err
	}
	how := "NOT encrypted"
	if encrypted {
		how = "encrypted with sops"
	}
	_, _ = fmt.Fprintf(log, "wrote %s (%s)\n", inv.display(target), how)
	return inv.warnClear(target, log)
}

// display shortens a path for messages.
func (inv *Inventory) display(path string) string {
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, path); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return path
}
