// provenance prepares and checks the build provenance of a release. For each
// binary talplate-* of the release folder it writes the attestation bundle next
// to it as <binary>.intoto.jsonl (the name that the OpenSSF Scorecard check
// Signed-Releases looks for), then runs "gh attestation verify" on the binary
// and fails if any verification fails.
//
//	provenance DIST BUNDLE OWNER/REPO
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const suffix = ".intoto.jsonl"

// binaries lists the files of the release that are built programs.
func binaries(dist string) ([]string, error) {
	all, err := filepath.Glob(filepath.Join(dist, "talplate-*"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range all {
		if strings.HasSuffix(f, suffix) {
			continue
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no talplate-* binaries in %s", dist)
	}
	return out, nil
}

// verifier checks one file against its bundle; the real one calls gh.
type verifier func(file, bundle, repo string) error

func ghVerify(file, bundle, repo string) error {
	cmd := exec.Command("gh", "attestation", "verify", "--repo", repo, "--bundle", bundle, "--", file) //nolint:gosec // G204: a program with an argument list, never a shell
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// run writes a bundle copy for each binary and verifies it. It stops at the
// first failure.
func run(dist, bundle, repo string, verify verifier) error {
	data, err := os.ReadFile(bundle) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return fmt.Errorf("%s is empty", bundle)
	}
	files, err := binaries(dist)
	if err != nil {
		return err
	}
	for _, f := range files {
		b := f + suffix
		if err := os.WriteFile(b, data, 0o600); err != nil { //nolint:gosec // G703: the path is a binary of the release folder given by the release job
			return err
		}
		if err := verify(f, b, repo); err != nil {
			return fmt.Errorf("verify %s: %w", filepath.Base(f), err)
		}
	}
	return nil
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: provenance DIST BUNDLE OWNER/REPO")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3], ghVerify); err != nil {
		fmt.Fprintln(os.Stderr, "provenance:", err)
		os.Exit(1)
	}
}
