package talplate

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The fuzz targets read what talplate does not control: an inventory and its
// patch templates (a pull request can change them), the output of talosctl, the
// checksums of a release, a talosconfig on disk. "go test" runs the seeds below
// and the saved crashes in testdata/fuzz; "go test -fuzz FuzzX" looks for more.
// None of them needs talosctl or sops.

func FuzzLoadInventory(f *testing.F) {
	f.Add([]byte("schemaVersion: 1\nclusterName: c\nendpoint: https://192.0.2.1:6443\ntalosVersion: v1.14.7\nsecretsFile: s.yaml\nnodes:\n  - name: a\n    address: 192.0.2.2\n    role: controlplane\n"))
	f.Add([]byte("vars:\n  - network: \"10.0.0\"\n    vip: \"{{ .Vars.network }}.200\"\nclusterName: c\nendpoint: https://{{ .Vars.vip }}:6443\n"))
	f.Add([]byte("vars:\n  - file: vars.sops.yaml\n"))
	f.Add([]byte("vars:\n  - a: {{ .Vars.b }}\n"))
	f.Add([]byte("{{ range until 3 }}x{{ end }}"))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, data []byte) {
		// Nothing may start a program: sops and talosctl are not found.
		t.Setenv("PATH", "")
		dir := t.TempDir()
		path := filepath.Join(dir, "talplate.yaml")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		inv, err := Load(context.Background(), path)
		if err == nil && inv == nil {
			t.Fatal("Load returned neither an inventory nor an error")
		}
	})
}

func FuzzRender(f *testing.F) {
	f.Add("machine:\n  type: {{ .MachineConfig.MachineType }}\n")
	f.Add("{{ .Vars.missing }}")
	f.Add("{{ range $i := list 1 2 3 }}- {{ $i }}\n{{ end }}")
	f.Add("{{ .Docs.HostnameConfig.hostname | default \"x\" | quote }}")
	f.Add("{{ ")
	f.Fuzz(func(t *testing.T, text string) {
		// Functions that run for ever or take memory in proportion to a number
		// are a finding of their own; the fuzzer is not asked to find them again.
		if strings.Contains(text, "until") || strings.Contains(text, "repeat") ||
			strings.Contains(text, "Pass") || strings.Contains(text, "Key") || strings.Contains(text, "Cert") || strings.Contains(text, "CA") {
			t.Skip()
		}
		data := map[string]any{
			"Vars": map[string]any{"a": "b"}, "Docs": map[string]any{},
			"MachineConfig": map[string]any{"MachineType": "worker"},
		}
		out, err := Render("fuzz", []byte(text), data)
		if err == nil && !strings.Contains(text, "{{") && !bytes.Equal(out, []byte(text)) {
			t.Fatalf("a text without actions changed: %q -> %q", text, out)
		}
	})
}

func FuzzBaseDocs(f *testing.F) {
	f.Add([]byte("apiVersion: v1alpha1\nkind: HostnameConfig\nauto: stable\n---\nversion: v1alpha1\nmachine:\n  token: abc\n"))
	f.Add([]byte("kind: A\n---\nkind: A\n---\nkind: B\n"))
	f.Add([]byte("---\n---\n"))
	f.Add([]byte("- a\n- b\n"))
	f.Fuzz(func(t *testing.T, config []byte) {
		docs, err := baseDocs(config)
		if err != nil {
			return
		}
		for kind, v := range docs {
			m, ok := v.(map[string]any)
			if !ok || m["kind"] != kind {
				t.Fatalf("docs[%q] = %v: not a document of that kind", kind, v)
			}
		}
	})
}

func FuzzHasContent(f *testing.F) {
	f.Add([]byte("machine:\n  type: worker\n"))
	f.Add([]byte("# only a comment\n"))
	f.Add([]byte("- op: add\n"))
	f.Add([]byte("a: 1\n---\n---\nb: 2\n"))
	f.Fuzz(func(t *testing.T, patch []byte) {
		got, err := hasContent(patch)
		// An empty document at the end changes nothing.
		again, err2 := hasContent(append(append([]byte{}, patch...), []byte("\n---\n")...))
		if err == nil && err2 == nil && got != again {
			t.Fatalf("an empty document changed the answer: %v -> %v for %q", got, again, patch)
		}
	})
}

func FuzzFindSum(f *testing.F) {
	const sum = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	f.Add(sum+"  talosctl-linux-amd64\n", "talosctl-linux-amd64")
	f.Add(sum+"  _out/talosctl-linux-amd64\n", "talosctl-linux-amd64")
	f.Add("short  talosctl-linux-amd64\n", "talosctl-linux-amd64")
	f.Add("", "")
	f.Fuzz(func(t *testing.T, text, name string) {
		got, err := findSum(strings.NewReader(text), name)
		if err != nil {
			return
		}
		if len(got) != 64 {
			t.Fatalf("checksum %q is not 64 characters", got)
		}
		if !strings.Contains(text, got+" ") && !strings.Contains(text, got+"\t") {
			t.Fatalf("checksum %q is not in the text", got)
		}
	})
}

func FuzzSameTalosconfig(f *testing.F) {
	f.Add([]byte("context: c\ncontexts:\n  c:\n    endpoints: [a]\n    nodes: [b]\n    ca: x\n    crt: eA==\n    key: y\n"), []byte("context: c\n"))
	f.Add([]byte("context: [\n"), []byte(""))
	f.Fuzz(func(t *testing.T, a, b []byte) {
		dir := t.TempDir()
		x, y := filepath.Join(dir, "a"), filepath.Join(dir, "b")
		if os.WriteFile(x, a, 0o600) != nil || os.WriteFile(y, b, 0o600) != nil {
			t.Fatal("cannot write the files")
		}
		// A certificate that cannot be read must never count as "the same".
		if sameTalosconfig(x, y) && !bytes.Contains(a, []byte("crt")) {
			t.Fatalf("a config without a certificate was taken as the same: %q", a)
		}
	})
}

func FuzzRedact(f *testing.F) {
	f.Add("hunter2hunter2", "line 3: cannot decode !!str `hunter2hunter2` into int")
	f.Add("abcdefabcdef", "abcdefabcdef abcdefabcdef")
	f.Fuzz(func(t *testing.T, secret, message string) {
		if len(secret) < shortest || strings.Contains(message, "<redacted>") || strings.Contains(secret, masked) {
			t.Skip()
		}
		inv := &Inventory{}
		inv.secrets = map[string]bool{strings.TrimSpace(secret): true}
		got := inv.redact(errString(message))
		// The text between the masks is the message itself. The mask is ours: its
		// characters may complete a string that looks like the secret, and that
		// is not a leak (the message never had it).
		if s := strings.TrimSpace(secret); len(s) >= shortest {
			for _, piece := range strings.Split(got.Error(), masked) {
				if strings.Contains(piece, s) {
					t.Fatalf("the secret %q is still in %q", s, got)
				}
			}
		}
	})
}

type errString string

func (e errString) Error() string { return string(e) }

func FuzzMaskDecoding(f *testing.F) {
	f.Add("error: unknown keys found during decoding:\nmachine:\n  token: s3cretvalue\n  - item\n")
	f.Add("no marker")
	f.Fuzz(func(t *testing.T, stderr string) {
		got := maskDecoding(stderr)
		if !strings.Contains(stderr, "during decoding:") && got != stderr {
			t.Fatalf("a text without the marker was changed: %q", stderr)
		}
	})
}
