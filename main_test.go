package main

import (
	"bytes"
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zystem/talplate/internal/talplate"
)

func doc(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestExitCodes(t *testing.T) {
	for args, want := range map[string]int{
		"": 2, "help": 0, "version": 0, "nonsense": 2, "gen -h": 0, "gen -nonsense": 2,
		"gen extra": 2, "upgrade -h": 0, "upgrade -dry-run": 2, "gen -c /nonexistent.yaml": 1,
	} {
		if got := run(context.Background(), strings.Fields(args), io.Discard, io.Discard); got != want {
			t.Errorf("talplate %s: exit %d, want %d", args, got, want)
		}
	}
}

// The reference quotes every help text exactly.
func TestReferenceHasHelp(t *testing.T) {
	ref := doc(t, "docs/reference.md")
	for _, command := range []string{"help", "gen -h", "gensecret -h", "apply -h", "upgrade -h"} {
		var out bytes.Buffer
		run(context.Background(), strings.Fields(command), &out, &out)
		if block := "```\n" + out.String() + "```\n"; !strings.Contains(ref, block) {
			t.Errorf("docs/reference.md lacks the output of \"talplate %s\":\n%s", command, block)
		}
	}
}

// Every key of the inventory has a row in the reference.
func TestReferenceHasKeys(t *testing.T) {
	ref := doc(t, "docs/reference.md")
	for prefix, typ := range map[string]reflect.Type{
		"":         reflect.TypeFor[talplate.Inventory](),
		"roles.*.": reflect.TypeFor[talplate.Role](),
		"nodes[].": reflect.TypeFor[talplate.Node](),
	} {
		for i := range typ.NumField() {
			// An unexported field is not a key of the inventory.
			if !typ.Field(i).IsExported() {
				continue
			}
			key := typ.Field(i).Tag.Get("yaml")
			if key != "-" && !strings.Contains(ref, "\n| `"+prefix+key+"` |") {
				t.Errorf("docs/reference.md has no row for %s%s", prefix, key)
			}
		}
	}
}

// Every message of talplate is in the troubleshooting page.
func TestTroubleshootingHasMessages(t *testing.T) {
	page := doc(t, "docs/troubleshooting.md")
	files, err := filepath.Glob("internal/talplate/*.go")
	if err != nil {
		t.Fatal(err)
	}
	verbs := regexp.MustCompile(`%[a-z]`)
	checked := 0
	for _, file := range append(files, "main.go") {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		tree, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			var name string
			switch f := call.Fun.(type) {
			case *ast.Ident:
				name = f.Name
			case *ast.SelectorExpr:
				if x, ok := f.X.(*ast.Ident); ok {
					name = x.Name + "." + f.Sel.Name
				}
			}
			if name != "add" && name != "fmt.Errorf" && name != "errors.New" {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				return true
			}
			format, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			longest := ""
			for _, part := range verbs.Split(format, -1) {
				if part = strings.Trim(part, " :\n"); len(part) > len(longest) {
					longest = part
				}
			}
			// "%s: %w" and the like carry no words of their own.
			if len(longest) >= 8 {
				checked++
				if !strings.Contains(page, longest) {
					t.Errorf("%s: docs/troubleshooting.md has no %q", file, longest)
				}
			}
			return true
		})
	}
	if checked < 20 {
		t.Errorf("only %d messages found; the search is broken", checked)
	}
}

// The commands of "Try it" in the README print what the README shows.
func TestReadmeTryIt(t *testing.T) {
	_, section, ok := strings.Cut(doc(t, "README.md"), "\n## Try it\n")
	if !ok {
		t.Fatal("no Try it section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	pairs := regexp.MustCompile("(?s)```bash\n(.*?)```\n\n```\n(.*?)```\n").FindAllStringSubmatch(section, -1)
	if len(pairs) == 0 || len(pairs) != strings.Count(section, "```bash\n") {
		t.Fatalf("%d of %d commands are followed by their output", len(pairs), strings.Count(section, "```bash\n"))
	}

	talosctl := os.Getenv("TALOSCTL")
	if talosctl == "" {
		t.Fatal("set TALOSCTL to a talosctl v1.14.7 binary")
	}
	talosctl, err := filepath.Abs(talosctl)
	if err != nil {
		t.Fatal(err)
	}
	bin, work := t.TempDir(), t.TempDir()
	if err := os.Symlink(talosctl, filepath.Join(bin, "talosctl")); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "talplate"), ".").CombinedOutput(); err != nil { //nolint:gosec // G204: a program with an argument list, never a shell
		t.Fatalf("%v: %s", err, out)
	}
	version, err := exec.Command(talosctl, "version", "--client").Output() //nolint:gosec // G204: a program with an argument list, never a shell
	if err != nil {
		t.Fatal(err)
	}
	tag := regexp.MustCompile(`Tag:\s*(\S+)`).FindSubmatch(version)
	if tag == nil {
		t.Fatalf("no version in %s", version)
	}
	// Releases before 1.14 take the old format: the same commands print the same
	// with the example that is written for it.
	source, pinned := "examples/demo", "talos: v1.14.7 "
	if parts := strings.Split(string(tag[1]), "."); len(parts) > 1 {
		if minor, err := strconv.Atoi(parts[1]); err == nil && minor < 14 {
			source, pinned = "examples/demo-v1alpha1", "talos: v1.13.12 "
		}
	}
	if err := os.CopyFS(filepath.Join(work, "examples", "demo"), os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	demo := filepath.Join(work, "examples", "demo", "talplate.yaml")
	text := doc(t, demo)
	if !strings.Contains(text, pinned) {
		t.Fatalf("the demo no longer says %q", pinned)
	}
	if err := os.WriteFile(demo, []byte(strings.Replace(text, pinned, "talos: "+string(tag[1])+" ", 1)), 0o600); err != nil { //nolint:gosec // G703: the path is in the test's own temporary copy
		t.Fatal(err)
	}
	// Left over when someone ran the demo inside the repository.
	_ = os.Remove(filepath.Join(work, "examples", "demo", "secrets.yaml"))
	_ = os.RemoveAll(filepath.Join(work, "examples", "demo", "clusterconfig"))

	for _, p := range pairs {
		cmd := exec.Command("sh", "-ec", p[1]) //nolint:gosec // G204: a program with an argument list, never a shell
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", p[1], err, out)
		}
		if string(out) != p[2] {
			t.Errorf("%sprints:\n%sthe README shows:\n%s", p[1], out, p[2])
		}
	}
}

// A run that is ended from outside removes its temporary directory, which holds
// the decrypted secrets.
func TestSignalsRemoveTemporaryFiles(t *testing.T) {
	work, bin := t.TempDir(), filepath.Join(t.TempDir(), "talplate")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil { //nolint:gosec // G204: a program with an argument list, never a shell
		t.Fatalf("%v: %s", err, out)
	}
	started := filepath.Join(work, "started")
	// Answers "version", then hangs in "gen config" after saying that it started.
	write := func(name, content string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("talosctl", "#!/bin/sh\nif [ \"$1\" = version ]; then printf 'Tag: v1.14.7\\n'; exit 0; fi\n: > "+started+"\nexec sleep 60\n", 0o755)
	write("secrets.yaml", "cluster: {secret: do-not-leave-me}\n", 0o600)
	write("talplate.yaml", `schemaVersion: 1
clusterName: t
endpoint: https://192.0.2.10:6443
talosVersion: v1.14.7
talosctl: ./talosctl
secretsFile: secrets.yaml
nodes:
  - {name: cp, address: 192.0.2.11, role: controlplane}
`, 0o600)

	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		_ = os.Remove(started)
		tmp := t.TempDir()
		cmd := exec.Command(bin, "gen", "-c", filepath.Join(work, "talplate.yaml")) //nolint:gosec // G204: a program with an argument list, never a shell
		cmd.Env = append(os.Environ(), "TMPDIR="+tmp)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(20 * time.Second)
		for {
			if _, err := os.Stat(started); err == nil {
				break
			}
			if time.Now().After(deadline) {
				_ = cmd.Process.Kill()
				t.Fatalf("%v: talosctl did not start", sig)
			}
			time.Sleep(20 * time.Millisecond)
		}
		if left, _ := filepath.Glob(filepath.Join(tmp, "talplate-*", "secrets.yaml")); len(left) != 1 {
			t.Errorf("%v: expected the secrets in the temporary directory, found %v", sig, left)
		}
		if err := cmd.Process.Signal(sig); err != nil {
			t.Fatal(err)
		}
		_ = cmd.Wait()
		if left, _ := os.ReadDir(tmp); len(left) != 0 {
			t.Errorf("%v: left %v", sig, left)
		}
		if code := cmd.ProcessState.ExitCode(); code != 1 {
			t.Errorf("%v: exit %d", sig, code)
		}
	}
}

// A reader that goes away ("talplate gen | head") must not kill the run before
// it has removed its temporary directory.
func TestClosedOutput(t *testing.T) {
	talosctl, err := filepath.Abs(os.Getenv("TALOSCTL"))
	if err != nil || os.Getenv("TALOSCTL") == "" {
		t.Fatal("set TALOSCTL to a talosctl binary")
	}
	work, bin := t.TempDir(), filepath.Join(t.TempDir(), "talplate")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil { //nolint:gosec // G204: a program with an argument list, never a shell
		t.Fatalf("%v: %s", err, out)
	}
	version, err := exec.Command(talosctl, "version", "--client").Output() //nolint:gosec // G204: a program with an argument list, never a shell
	if err != nil {
		t.Fatal(err)
	}
	tag := regexp.MustCompile(`Tag:\s*(\S+)`).FindSubmatch(version)
	if tag == nil {
		t.Fatalf("no version in %s", version)
	}
	inventory := "schemaVersion: 1\nclusterName: t\nendpoint: https://192.0.2.10:6443\ntalosVersion: " + string(tag[1]) +
		"\ntalosctl: " + talosctl + "\nsecretsFile: secrets.yaml\nnodes:\n  - {name: cp, address: 192.0.2.11, role: controlplane}\n"
	path := filepath.Join(work, "talplate.yaml")
	if err := os.WriteFile(path, []byte(inventory), 0o600); err != nil { //nolint:gosec // G703: the path is made from the cache directory and the validated talosVersion, or from the test's own temporary directory
		t.Fatal(err)
	}
	if out, err := exec.Command(bin, "gensecret", "-c", path).CombinedOutput(); err != nil { //nolint:gosec // G204: a program with an argument list, never a shell
		t.Fatalf("%v: %s", err, out)
	}
	tmp := t.TempDir()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	_ = read.Close()
	defer func() { _ = write.Close() }()
	cmd := exec.Command(bin, "gen", "-c", path) //nolint:gosec // G204: a program with an argument list, never a shell
	cmd.Env = append(os.Environ(), "TMPDIR="+tmp)
	cmd.Stdout, cmd.Stderr = write, write
	if err := cmd.Run(); err != nil {
		t.Errorf("gen with a closed output: %v", err)
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Errorf("left %v", left)
	}
	if _, err := os.Stat(filepath.Join(work, "clusterconfig", "t-cp.yaml")); err != nil {
		t.Error(err)
	}
}

func TestVersionLine(t *testing.T) {
	oldVersion, oldCommit := version, commit
	t.Cleanup(func() { version, commit = oldVersion, oldCommit })
	version, commit = "v1.2.3", "0123456789abcdef0123456789abcdef01234567"
	want := "talplate v1.2.3 (commit 0123456789abcdef0123456789abcdef01234567)"
	if got := versionLine(); got != want {
		t.Fatalf("versionLine() = %q, want %q", got, want)
	}
	commit = "unknown"
	if got := versionLine(); !strings.HasSuffix(got, "(commit unknown)") {
		t.Fatalf("a build with no commit says %q", got)
	}
}
