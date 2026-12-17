package tools_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func script(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(name)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCheckDCO(t *testing.T) {
	check := script(t, "check-dco.sh")
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=A", "-c", "user.email=a@example.com", "-c", "commit.gpgsign=false"}, args...)...) //nolint:gosec // G204: a program with an argument list, never a shell
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run := func(base string) error {
		cmd := exec.Command("sh", check, base, "HEAD") //nolint:gosec // G204: a program with an argument list, never a shell
		cmd.Dir = dir
		return cmd.Run()
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "start")
	git("tag", "start")
	git("commit", "-q", "--allow-empty", "-s", "-m", "signed")
	if err := run("start"); err != nil {
		t.Errorf("a signed commit: %v", err)
	}
	git("tag", "signed")
	git("commit", "-q", "--allow-empty", "-m", "someone else\n\nSigned-off-by: B <b@example.com>")
	if run("signed") == nil {
		t.Error("a sign-off of someone else passed")
	}
	git("commit", "-q", "--allow-empty", "-m", "none")
	if run("start") == nil {
		t.Error("an unsigned commit passed")
	}
	if run("no-such-commit") == nil {
		t.Error("an unknown base passed")
	}
}

func TestMinCoverage(t *testing.T) {
	check := script(t, "min-coverage.sh")
	for input, ok := range map[string]bool{
		"total:\t(statements)\t87.5%\n": true,
		"total:\t(statements)\t80.0%\n": true,
		"total:\t(statements)\t79.9%\n": false,
		"total:\t(statements)\t9.0%\n":  false,
		"no total here\n":               false,
		"":                              false,
	} {
		cmd := exec.Command("sh", check, "80") //nolint:gosec // G204: a program with an argument list, never a shell
		cmd.Stdin = strings.NewReader(input)
		if err := cmd.Run(); (err == nil) != ok {
			t.Errorf("%q: %v", input, err)
		}
	}
}
