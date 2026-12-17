package talplate

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ApplyOptions change the printed commands.
type ApplyOptions struct {
	OutDir   string
	Insecure bool
	DryRun   bool
	Nodes    []string // all nodes when empty
}

var plainRe = regexp.MustCompile(`^[A-Za-z0-9_./:=@,+-]+$`)

func quote(s string) string {
	if plainRe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// talosctlCommand is talosctl as it is typed in a shell: a bare name would be
// looked up in PATH, so a file in the current directory gets "./".
func (inv *Inventory) talosctlCommand() string {
	path := inv.TalosctlPath()
	if !strings.ContainsRune(path, '/') {
		return path
	}
	if short := inv.display(path); strings.ContainsRune(short, '/') {
		return short
	} else {
		return "./" + short
	}
}

// ApplyCommands prints the talosctl commands that apply the generated configs,
// control planes first. It runs nothing.
func ApplyCommands(inv *Inventory, opt ApplyOptions, out io.Writer) error {
	dir, err := inv.OutDir(opt.OutDir)
	if err != nil {
		return err
	}
	nodes, err := inv.selectNodes(opt.Nodes)
	if err != nil {
		return err
	}
	if err := inv.checkFresh(dir); err != nil {
		return err
	}
	// Nothing is downloaded here; without a talosctl the plain name is printed.
	inv.findTalosctl(context.Background())
	var lines []string
	for _, n := range nodes {
		file := filepath.Join(dir, inv.FileName(n))
		if _, err := os.Stat(file); err != nil {
			return fmt.Errorf("%w; run \"talplate gen\" first", err)
		}
		args := []string{inv.talosctlCommand()}
		if !opt.Insecure {
			args = append(args, "--talosconfig", inv.display(filepath.Join(dir, "talosconfig")))
		}
		args = append(args, "apply-config", "--nodes", n.Address)
		if opt.Insecure {
			// A node in maintenance mode is reached directly.
			args = append(args, "--endpoints", n.Address, "--insecure")
		}
		args = append(args, "--file", inv.display(file))
		if opt.DryRun {
			args = append(args, "--dry-run")
		}
		lines = append(lines, commandLine(args))
	}
	for _, l := range lines {
		_, _ = fmt.Fprintln(out, l)
	}
	return nil
}
