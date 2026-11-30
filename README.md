# talplate

talplate generates the Talos machine configs of every node of a cluster from one
inventory and a few patch templates, by driving `talosctl`. It uses no Talos Go
libraries, so a new Talos release needs a new `talosctl`, not a new talplate.

## When to use it

Use it when you run Talos **1.6 or later**, keep your cluster in files, and want
to write a setting once for all nodes or for one role.

Do not use it:

- for nodes running Talos 1.5 or older;
- when you need talplate to change nodes: it writes files and prints commands;
- as a drop-in replacement for talhelper: `talconfig.yaml` is not read.

## The parts

```
talplate.yaml ──┐
patches/*.yaml ─┼─► talplate ──► talosctl gen config / machineconfig patch / validate
secrets file ───┘       │
                        └──────► clusterconfig/<cluster>-<node>.yaml, talosconfig
```

For every node: the base config of its role, then the cluster patches, the role
patches and the node patches. The later one wins. Nothing is written unless every
node validates.

## Try it

You need Go 1.26 or later. With no `talosctl` **v1.14.7** in `PATH`, talplate downloads it
(about 120 MB) next to the inventory. No machine and no cluster is touched. Build talplate and put it in `PATH`:

    go build -o ~/.local/bin/talplate .

Run the rest in the directory of this repository. Copy the demo cluster and make
its secrets:

```bash
cp -r examples/demo demo
talplate gensecret -c demo/talplate.yaml
```

```
wrote demo/secrets.yaml (NOT encrypted)
warning: demo/secrets.yaml is not encrypted and holds all keys of the cluster; encrypt it with sops:
  sops --encrypt --age <your age public key> --in-place demo/secrets.yaml
  (without --age when a .sops.yaml has a rule for the file)
```

The warning is expected here: the demo keys belong to no cluster. Generate the
configs:

```bash
talplate gen -c demo/talplate.yaml
```

```
wrote demo/clusterconfig/demo-cp-1.yaml
wrote demo/clusterconfig/demo-w-1.yaml
wrote demo/clusterconfig/talosconfig
warning: demo/secrets.yaml is not encrypted and holds all keys of the cluster; encrypt it with sops:
  sops --encrypt --age <your age public key> --in-place demo/secrets.yaml
  (without --age when a .sops.yaml has a rule for the file)
```

See how they would be applied:

```bash
talplate apply -c demo/talplate.yaml
```

```
talosctl --talosconfig demo/clusterconfig/talosconfig apply-config --nodes 192.0.2.91 --file demo/clusterconfig/demo-cp-1.yaml
talosctl --talosconfig demo/clusterconfig/talosconfig apply-config --nodes 192.0.2.94 --file demo/clusterconfig/demo-w-1.yaml
```

Next: change `demo/patches/all.yaml` and run `gen` again, then read the
[reference](docs/reference.md).

## Install

| Way | For |
|---|---|
| a binary from the [releases](https://github.com/zystem/talplate/releases) | tests and production |
| `go install github.com/zystem/talplate@v0.1.0` | who has Go 1.26 or later |
| `make build` in this repository; the binary is `build/talplate` | working on talplate |

Binaries are built for Linux and macOS, amd64 and arm64. Only linux/amd64 was
tested. A release is built and signed by its GitHub Actions workflow with
[Sigstore](https://www.sigstore.dev/) (no long-lived key). Download the binary,
`SHA256SUMS` and `SHA256SUMS.sigstore.json`, then check the signature with
[cosign](https://github.com/sigstore/cosign) (set `V` to the release):

    V=v0.1.0
    cosign verify-blob --bundle SHA256SUMS.sigstore.json \
      --certificate-identity "https://github.com/zystem/talplate/.github/workflows/release.yml@refs/tags/$V" \
      --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
    Verified OK

and the binary against the checksums:

    sha256sum --ignore-missing -c SHA256SUMS
    talplate-linux-amd64: OK

With the GitHub CLI, `gh attestation verify talplate-linux-amd64 --repo zystem/talplate`
checks where a binary was built.

## Words

| Word | Meaning |
|---|---|
| inventory | `talplate.yaml`: the cluster and its nodes |
| patch | a piece of Talos machine config merged into another |
| patch template | a patch with `{{ }}` expressions, rendered once for each node |
| secrets bundle | the certificate authorities and tokens of a cluster (`talosctl gen secrets`) |
| document | one `---` part of a machine config, named by its `kind` |

## Documents

See [docs/README.md](docs/README.md).

## Status

2026-12-01: the tests pass with `talosctl` 1.6.0, 1.7.6, 1.8.4, 1.9.6, 1.10.6, 1.11.6,
1.12.12, 1.13.12, 1.14.2 and 1.14.7, `sops` 3.7.3 and Go 1.24.2 on
Linux. The generated configs pass `talosctl validate --strict`. **They have not
been applied to a node.**
The download of `talosctl` v1.14.2 from GitHub was run once the same day on
linux/amd64; the tests themselves use a local test server.

With Go 1.27.4 on the same day the tests were run with `talosctl` 1.6.0 and
1.14.7.

## License

[MIT](LICENSE).
