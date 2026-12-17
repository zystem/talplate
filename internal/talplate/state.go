package talplate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// stateFile holds, next to the configs, a sum of everything they were made from.
const stateFile = ".talplate.sum"

// inputSum is one SHA-256 over the inventory, the secrets bundle, every patch
// file and every vars file, as they are on disk (encrypted files stay
// encrypted). What templates read from the environment is not part of it.
func (inv *Inventory) inputSum() (string, error) {
	files := []string{inv.Path, inv.Resolve(inv.SecretsFile)}
	for _, f := range inv.varsFiles {
		files = append(files, inv.Resolve(f))
	}
	for _, n := range inv.Nodes {
		files = append(files, inv.PatchFiles(n)...)
		for _, src := range n.Vars {
			if src.File != "" {
				files = append(files, inv.Resolve(src.File))
			}
		}
	}
	slices.Sort(files)
	sum := sha256.New()
	for _, path := range slices.Compact(files) {
		data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
		// A missing file changes the sum; the step that needs it says so with
		// the name of the node.
		if errors.Is(err, os.ErrNotExist) {
			data = []byte("\x00missing")
		} else if err != nil {
			return "", err
		}
		// The name relative to the inventory, so that a moved cluster directory
		// keeps its sum; the length, so that no two sets of files look alike.
		name, err := filepath.Rel(inv.Dir, path)
		if err != nil {
			name = path
		}
		_, _ = fmt.Fprintf(sum, "%s\x00%d\x00", name, len(data))
		sum.Write(data)
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// writeState records the sum of the inputs next to the configs.
func writeState(dir, sum string) error {
	f, err := os.CreateTemp(dir, ".talplate-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = io.WriteString(f, sum+"\n")
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, stateFile))
}

// checkFresh fails when the configs in dir were not made from the current
// inventory and files.
func (inv *Inventory) checkFresh(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, stateFile)) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w; run \"talplate gen\" first", err)
	} else if err != nil {
		return err
	}
	sum, err := inv.inputSum()
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(data)) != sum {
		return fmt.Errorf("the configs in %s are older than the inventory, a patch, a vars file or the secrets; run \"talplate gen\" again", inv.display(dir))
	}
	return nil
}
