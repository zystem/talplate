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
	"testing"

	"github.com/zystem/talplate/internal/talplate"
)

func doc(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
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
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "talplate"), ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	version, err := exec.Command(talosctl, "version", "--client").Output()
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
	if err := os.WriteFile(demo, []byte(strings.Replace(text, pinned, "talos: "+string(tag[1])+" ", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	// Left over when someone ran the demo inside the repository.
	os.Remove(filepath.Join(work, "examples", "demo", "secrets.yaml"))
	os.RemoveAll(filepath.Join(work, "examples", "demo", "clusterconfig"))

	for _, p := range pairs {
		cmd := exec.Command("sh", "-ec", p[1])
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
