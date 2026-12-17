package talplate

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// releases is where talosctl comes from; tests point it at their own server.
var releases = "https://github.com/siderolabs/talos/releases/download"

// assetName is the name of the talosctl file of a release for this machine.
func assetName(goos, goarch string) string {
	if goarch == "arm" {
		goarch = "armv7"
	}
	name := "talosctl-" + goos + "-" + goarch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// localTalosctl is where a downloaded talosctl is kept: next to the inventory,
// with the version in the name.
func (inv *Inventory) localTalosctl() string {
	name := "talosctl-" + inv.TalosVersion
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(inv.Dir, name)
}

// findTalosctl chooses the talosctl when the inventory names none: the file
// downloaded earlier, or else a talosctl in PATH of exactly talosVersion. It
// reports false when neither is there.
func (inv *Inventory) findTalosctl(ctx context.Context) bool {
	if inv.Talosctl != "" || inv.found != "" {
		return true
	}
	if info, err := os.Stat(inv.localTalosctl()); err == nil && !info.IsDir() {
		inv.found = inv.localTalosctl()
		return true
	}
	if path, err := exec.LookPath("talosctl"); err == nil {
		if v, err := talosctlVersion(ctx, path); err == nil && v == inv.TalosVersion {
			inv.found = "talosctl"
			return true
		}
	}
	return false
}

// download fetches talosctl of talosVersion next to the inventory. The file gets
// its name only when its SHA-256 is the one in sha256sum.txt of the release.
func (inv *Inventory) download(ctx context.Context, log io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	asset := assetName(runtime.GOOS, runtime.GOARCH)
	base := releases + "/" + inv.TalosVersion + "/"

	want, err := checksum(ctx, base+"sha256sum.txt", asset)
	if err != nil {
		return err
	}
	target := inv.localTalosctl()
	// Ignored before it exists, so that it cannot be committed by accident.
	if err := ignore(filepath.Join(inv.Dir, ".gitignore"), "/talosctl-v*"); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(log, "downloading %s\n", base+asset)
	body, err := get(ctx, base+asset)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	f, err := os.CreateTemp(inv.Dir, ".talplate-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }() // fails after the rename, which is fine
	sum := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, sum), body)
	if err := errors.Join(err, f.Chmod(0o755), f.Close()); err != nil {
		return fmt.Errorf("download of %s: %w", asset, err)
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != want {
		return fmt.Errorf("checksum of %s differs: got %s, sha256sum.txt has %s", asset, got, want)
	}
	if err := os.Rename(f.Name(), target); err != nil {
		return err
	}
	inv.remember(asset, want)
	_, _ = fmt.Fprintf(log, "wrote %s\n", inv.display(target))
	inv.found = target
	return nil
}

// The checksums of releases are remembered in the cache directory of the user,
// not next to the inventory: whoever can place a talosctl there could place a
// checksum with it.
func (inv *Inventory) sumFile(asset string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "talplate", inv.TalosVersion, asset+".sha256"), nil
}

// remember stores a checksum. A failure only means that the release is asked
// again the next time.
func (inv *Inventory) remember(asset, sum string) {
	file, err := inv.sumFile(asset)
	if err != nil || os.MkdirAll(filepath.Dir(file), 0o700) != nil {
		return
	}
	_ = os.WriteFile(file, []byte(sum+"\n"), 0o600) //nolint:gosec // G703: the path is made from the cache directory and the validated talosVersion, or from the test's own temporary directory
}

// verifyLocal checks the SHA-256 of the talosctl next to the inventory against
// the one of its release.
func (inv *Inventory) verifyLocal(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	asset := assetName(runtime.GOOS, runtime.GOARCH)
	path := inv.localTalosctl()

	var want string
	if file, err := inv.sumFile(asset); err == nil {
		if data, err := os.ReadFile(file); err == nil { //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
			want = strings.TrimSpace(string(data))
		}
	}
	fresh := want == ""
	if fresh {
		var err error
		if want, err = checksum(ctx, releases+"/"+inv.TalosVersion+"/sha256sum.txt", asset); err != nil {
			return fmt.Errorf("cannot check %s: %w; to use it anyway set talosctl in the inventory", inv.display(path), err)
		}
	}
	f, err := os.Open(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != want {
		return fmt.Errorf("%s is not the talosctl of release %s (SHA-256 %s, expected %s); it was not run: remove it, or set talosctl in the inventory", inv.display(path), inv.TalosVersion, got, want)
	}
	if fresh {
		inv.remember(asset, want)
	}
	return nil
}

func get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download of talosctl: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("download of talosctl: %s answered %s", url, resp.Status)
	}
	return resp.Body, nil
}

// checksum reads the line of a file from a sha256sum.txt.
func checksum(ctx context.Context, url, name string) (string, error) {
	body, err := get(ctx, url)
	if err != nil {
		return "", err
	}
	defer func() { _ = body.Close() }()
	sum, err := findSum(body, name)
	if errors.Is(err, errNoSum) {
		return "", fmt.Errorf("%s has no checksum for %s", url, name)
	}
	return sum, err
}

var errNoSum = errors.New("no checksum")

// findSum reads at most 1 MiB of a sha256sum.txt and returns the checksum of name.
func findSum(r io.Reader, name string) (string, error) {
	lines := bufio.NewScanner(io.LimitReader(r, 1<<20))
	for lines.Scan() {
		// Releases up to 1.7 name the files with their build directory.
		// The format is "SUM<space or tab>NAME": only those two separate the
		// fields (strings.Fields also splits on \v, \f and Unicode spaces), and
		// the sum must be hexadecimal.
		sum, file, ok := strings.Cut(lines.Text(), " ")
		if !ok {
			sum, file, ok = strings.Cut(lines.Text(), "\t")
		}
		file = strings.Trim(file, " \t\r")
		if _, err := hex.DecodeString(sum); ok && err == nil && len(sum) == 2*sha256.Size && !strings.ContainsAny(file, " \t") && strings.TrimPrefix(file, "_out/") == name {
			return sum, nil
		}
	}
	if err := lines.Err(); err != nil {
		return "", err
	}
	return "", errNoSum
}
