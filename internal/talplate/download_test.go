package talplate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The release server of these tests serves a script that answers "version" like
// talosctl does. Nothing is fetched from the internet.
func TestDownload(t *testing.T) {
	script := []byte("#!/bin/sh\nprintf 'Client:\\n\\tTag:         v1.14.7\\n'\n")
	asset := assetName(runtime.GOOS, runtime.GOARCH)
	good := fmt.Sprintf("%x", sha256.Sum256(script))
	var sums string
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch r.URL.Path {
		case "/v1.14.7/sha256sum.txt":
			_, _ = fmt.Fprint(w, sums)
		case "/v1.14.7/" + asset:
			_, _ = w.Write(script)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	old := releases
	releases = server.URL
	defer func() { releases = old }()
	// No talosctl in PATH, so that a download is needed.
	t.Setenv("PATH", t.TempDir())
	// The remembered checksums must not be those of the user.
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	newInventory := func() *Inventory {
		dir := t.TempDir()
		return &Inventory{TalosVersion: "v1.14.7", Dir: dir, Path: filepath.Join(dir, "talplate.yaml")}
	}
	for name, c := range map[string]struct{ sums, want string }{
		"wrong sum": {strings.Repeat("0", 64) + "  " + asset + "\n", "checksum of " + asset + " differs"},
		"no sum":    {good + "  talosctl-other\n", "has no checksum for " + asset},
	} {
		sums = c.sums
		inv := newInventory()
		err := inv.checkTalosctl(context.Background(), &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v", name, err)
		}
		if left, _ := filepath.Glob(filepath.Join(inv.Dir, "*talplate-*")); len(left) > 0 {
			t.Errorf("%s: left %v", name, left)
		}
		if _, err := os.Stat(inv.localTalosctl()); !os.IsNotExist(err) {
			t.Errorf("%s: a talosctl was kept: %v", name, err)
		}
	}

	// The form of old releases, with the build directory in the name.
	sums = good + "  _out/" + asset + "\n"
	if err := newInventory().checkTalosctl(context.Background(), &bytes.Buffer{}); err != nil {
		t.Errorf("_out/ form: %v", err)
	}

	sums = good + "  " + asset + "\n"
	inv := newInventory()
	var log bytes.Buffer
	if err := inv.checkTalosctl(context.Background(), &log); err != nil {
		t.Fatal(err)
	}
	if inv.TalosctlPath() != filepath.Join(inv.Dir, "talosctl-v1.14.7") {
		t.Errorf("path = %s", inv.TalosctlPath())
	}
	if got := read(t, filepath.Join(inv.Dir, ".gitignore")); got != "/talosctl-v*\n" {
		t.Errorf(".gitignore = %q", got)
	}

	// The next run uses the file and asks the server nothing.
	before := requests
	again := &Inventory{TalosVersion: "v1.14.7", Dir: inv.Dir}
	if err := again.checkTalosctl(context.Background(), &log); err != nil {
		t.Fatal(err)
	}
	if requests != before {
		t.Errorf("%d new requests", requests-before)
	}

	// A changed file is not run. It writes a mark if it is.
	mark := filepath.Join(inv.Dir, "ran")
	evil := []byte("#!/bin/sh\n: > " + mark + "\nprintf 'Client:\\n\\tTag:         v1.14.7\\n'\n")
	if err := os.WriteFile(inv.localTalosctl(), evil, 0o755); err != nil { //nolint:gosec // G306: a test program must be executable
		t.Fatal(err)
	}
	notRun := func(name string, i *Inventory, want string) {
		t.Helper()
		err := i.checkTalosctl(context.Background(), &log)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want %q", name, err, want)
		}
		if _, err := os.Stat(mark); !os.IsNotExist(err) {
			t.Errorf("%s: the file was run", name)
		}
	}
	notRun("changed", &Inventory{TalosVersion: "v1.14.7", Dir: inv.Dir}, "it was not run")

	// With no remembered checksum the release is asked: a file that came with the
	// directory is refused too, and a good one is accepted once.
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	notRun("shipped", &Inventory{TalosVersion: "v1.14.7", Dir: inv.Dir}, "it was not run")
	if err := os.WriteFile(inv.localTalosctl(), script, 0o755); err != nil { //nolint:gosec // G306: a test program must be executable
		t.Fatal(err)
	}
	before = requests
	for range 2 {
		if err := (&Inventory{TalosVersion: "v1.14.7", Dir: inv.Dir}).checkTalosctl(context.Background(), &log); err != nil {
			t.Fatal(err)
		}
	}
	if requests != before+1 {
		t.Errorf("%d requests for one unknown file", requests-before)
	}

	// Without the release nothing unknown is run.
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	releases = "http://127.0.0.1:1"
	if err := os.WriteFile(inv.localTalosctl(), evil, 0o755); err != nil { //nolint:gosec // G306: a test program must be executable
		t.Fatal(err)
	}
	notRun("offline", &Inventory{TalosVersion: "v1.14.7", Dir: inv.Dir}, "set talosctl in the inventory")
	releases = server.URL

	// A version the server does not have.
	missing := newInventory()
	missing.TalosVersion = "v1.99.0"
	if err := missing.checkTalosctl(context.Background(), &log); err == nil || !strings.Contains(err.Error(), "answered 404") {
		t.Errorf("error = %v", err)
	}

	// A talosctl in PATH of the right version is used without a download.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "talosctl"), script, 0o755); err != nil { //nolint:gosec // G306: a test program must be executable
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/bin:/usr/bin")
	before = requests
	inPath := newInventory()
	if err := inPath.checkTalosctl(context.Background(), &log); err != nil {
		t.Fatal(err)
	}
	if inPath.TalosctlPath() != "talosctl" || requests != before {
		t.Errorf("path = %s, requests %d", inPath.TalosctlPath(), requests-before)
	}
}

func TestAssetName(t *testing.T) {
	for in, want := range map[[2]string]string{
		{"linux", "amd64"}:   "talosctl-linux-amd64",
		{"darwin", "arm64"}:  "talosctl-darwin-arm64",
		{"linux", "arm"}:     "talosctl-linux-armv7",
		{"windows", "amd64"}: "talosctl-windows-amd64.exe",
	} {
		if got := assetName(in[0], in[1]); got != want {
			t.Errorf("%v: %s", in, got)
		}
	}
}
