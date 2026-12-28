# talplate

[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18315/badge)](https://www.bestpractices.dev/projects/18315)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/zystem/talplate/badge)](https://scorecard.dev/viewer/?uri=github.com/zystem/talplate)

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
| a `deb`, an `rpm` or an `AppImage` from the releases (linux/amd64 and linux/arm64, from the first release that has them) | a host that uses a package manager, or one file that runs anywhere |
| `go install github.com/zystem/talplate@v0.3.4` | who has Go 1.26 or later |
| `make build` in this repository; the binary is `build/talplate` | working on talplate |

Binaries are built for Linux and macOS, amd64 and arm64. Only linux/amd64 was
tested. A binary is one file: to install it, [verify it](docs/verifying-releases.md),
then

    install -m 755 talplate-linux-amd64 ~/.local/bin/talplate

and to uninstall it, delete that file. The packages hold the same binary (the same bytes
as the file of the archive) and are [verified](docs/verifying-releases.md#packages) the same way:

    sudo apt install ./talplate_<version>_amd64.deb     # Debian, Ubuntu
    sudo dnf install ./talplate-<version>-1.x86_64.rpm  # Fedora, RHEL
    chmod +x talplate-<version>-x86_64.AppImage         # any Linux; run it as talplate

The names are those of release 0.3.4 (replace `<version>` with `0.3.4`; the arm64 files are
`talplate_<version>_arm64.deb`, `talplate-<version>-1.aarch64.rpm` and
`talplate-<version>-aarch64.AppImage`). What was run on them is in
[verifying releases](docs/verifying-releases.md#packages). To uninstall,
`sudo apt remove talplate` or `sudo dnf remove talplate`; an AppImage is one file to delete.
New version: [upgrading](docs/upgrading.md).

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

## Questions, bugs, contributions

Bugs and ideas: [issues](https://github.com/zystem/talplate/issues). Changes:
[CONTRIBUTING.md](CONTRIBUTING.md). Security: [SECURITY.md](SECURITY.md).

## Status

2026-12-01: the tests pass in CI with `talosctl` 1.6.0 to 1.14.7 on Linux, and
the generated configs pass `talosctl validate --strict`. Configs for two of
the maintainer's clusters were compared with their nodes with
`apply-config --dry-run`.

## License

[MIT](LICENSE).
