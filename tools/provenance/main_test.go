package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func release(t *testing.T) (dist, bundle string) {
	t.Helper()
	dist = t.TempDir()
	for _, n := range []string{"talplate-linux-amd64", "talplate-darwin-arm64", "talplate.cdx.json", "LICENSE"} {
		write(t, filepath.Join(dist, n), "x")
	}
	bundle = filepath.Join(t.TempDir(), "bundle.jsonl")
	write(t, bundle, `{"mediaType":"bundle"}`)
	return dist, bundle
}

func TestRunWritesABundleForEachBinaryAndVerifiesIt(t *testing.T) {
	dist, bundle := release(t)
	var seen []string
	err := run(dist, bundle, "o/r", func(file, b, repo string) error {
		if repo != "o/r" || b != file+suffix {
			t.Errorf("verify(%s, %s, %s)", file, b, repo)
		}
		seen = append(seen, filepath.Base(file))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 {
		t.Fatalf("verified %v, want the two binaries", seen)
	}
	for _, n := range []string{"talplate-linux-amd64", "talplate-darwin-arm64"} {
		got, err := os.ReadFile(filepath.Join(dist, n+suffix)) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
		if err != nil || string(got) != `{"mediaType":"bundle"}` {
			t.Errorf("%s bundle: %q %v", n, got, err)
		}
	}
	for _, n := range []string{"talplate.cdx.json" + suffix, "LICENSE" + suffix} {
		if _, err := os.Stat(filepath.Join(dist, n)); err == nil {
			t.Errorf("%s must not exist", n)
		}
	}
}

func TestRunIgnoresBundlesOfAnEarlierRun(t *testing.T) {
	dist, bundle := release(t)
	for i := 0; i < 2; i++ {
		count := 0
		if err := run(dist, bundle, "o/r", func(string, string, string) error { count++; return nil }); err != nil {
			t.Fatal(err)
		}
		if count != 2 {
			t.Fatalf("run %d verified %d files, want 2", i+1, count)
		}
	}
}

func TestRunFailsWhenVerificationFails(t *testing.T) {
	dist, bundle := release(t)
	err := run(dist, bundle, "o/r", func(string, string, string) error { return errors.New("no match") })
	if err == nil {
		t.Fatal("a failed verification must fail the run")
	}
}

func TestRunFailsOnBadInput(t *testing.T) {
	dist, bundle := release(t)
	ok := func(string, string, string) error { return nil }
	if run(dist, filepath.Join(dist, "missing"), "o/r", ok) == nil {
		t.Error("missing bundle must fail")
	}
	write(t, bundle, "")
	if run(dist, bundle, "o/r", ok) == nil {
		t.Error("empty bundle must fail")
	}
	write(t, bundle, "{}")
	if run(t.TempDir(), bundle, "o/r", ok) == nil {
		t.Error("a folder without binaries must fail")
	}
	if err := run(dist, bundle, "o/r", ok); err != nil {
		t.Errorf("good input failed: %v", err)
	}
}

func TestGhVerifyFailsForAMissingFile(t *testing.T) {
	// Whatever gh does here (not installed, or no such file), it must be an error.
	if ghVerify(filepath.Join(t.TempDir(), "none"), "none", "o/r") == nil {
		t.Error("verifying a missing file must fail")
	}
}
