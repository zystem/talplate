# Reference

## Versions

| Part | Supported |
|---|---|
| Talos and `talosctl` | v1.6 and later, see [releases](#releases). `talosctl` must be exactly `talosVersion`. |
| `sops` | needed only for encrypted files; tested with 3.7.3 |
| Go (to build) | 1.26 or later; releases and CI use the `toolchain` of `go.mod` (1.27.5) |
| Operating system | tested on Linux only |

## Releases

talplate calls `talosctl` the same way for every release; what differs is the
config format, which your patches must follow:

| Release | Format | Patches |
|---|---|---|
| 1.6 – 1.11 | one `v1alpha1` document | old fields (`machine.*`, `cluster.*`); [examples/demo-v1alpha1](../examples/demo-v1alpha1) |
| 1.12 – 1.13 | the same, plus a `HostnameConfig` document | old fields; to set `machine.network.hostname`, delete that document (`$patch: delete`) |
| 1.14 and later | many documents | [migrate](migrate.md); [examples/demo](../examples/demo) |

Why 1.6: `gen secrets` exists since 1.2, but `gensecret -from` needs its
`--from-controlplane-config`, which came with 1.6 (Talos sources). 1.5 and older
are refused.

Tests on 2026-12-01, linux/amd64: all pass with 1.6.0, 1.7.6, 1.8.4, 1.9.6, 1.10.6,
1.11.6, 1.12.12, 1.13.12, 1.14.2 and 1.14.7. JSON patches are refused for every
release, also where `talosctl` would take them. Nothing older than 1.14 was
applied to a node.

## Commands

```
Usage: talplate <command> [flags]

Commands:
  gen        write the machine config of every node and the talosconfig
  gensecret  create the secrets bundle
  apply      print the talosctl commands that apply the configs (runs nothing)
  upgrade    print the talosctl commands that upgrade the nodes (runs nothing)
  version    print the version

"talplate <command> -h" lists the flags of a command.
```

Exit code: 0 done, 1 failed, 2 wrong use.

### gen

```
Usage of talplate gen:
  -c file
    	inventory file (default "talplate.yaml")
  -o directory
    	output directory (default: outDir of the inventory, or clusterconfig next to it)
```

Writes `<cluster>-<node>.yaml` for every node and `talosconfig` (mode 0600) to
`outDir`. A new output directory gets mode 0700.

What is kept out of git: **every file that is written**, before it is written.

- A directory that talplate makes (or an empty one) gets a `.gitignore` of `*`.
- A **shared** directory is one that holds the inventory, or has content and no
  `.gitignore` made by talplate. There one line for each generated file is added,
  the other lines stay, and a file that `.gitignore` did not list before is
  **not overwritten**: nothing is written then.

`gen` also writes `.talplate.sum`: a SHA-256 over the inventory, the secrets
bundle and every patch and vars file. `apply` and `upgrade` print nothing when
it no longer matches. **Environment variables that templates read are not part
of it**: run `gen` again after changing one.

Configs of nodes that left the inventory are named in a warning and **not
removed**. An existing `talosconfig` is kept while its CA, endpoints and nodes are
the same and its certificate is valid for more than 30 days.

### gensecret

```
Usage of talplate gensecret:
  -c file
    	inventory file (default "talplate.yaml")
  -from file
    	take the secrets from this control plane machine config file
```

Writes `secretsFile`. It never overwrites. A file name containing `.sops.` is
encrypted with `sops` (the rules of the `.sops.yaml` next to the inventory or
above it). **Any other name is
stored in clear text.** With `-from`, the secrets of an existing cluster are
taken from a control plane machine config.

### apply

```
Usage of talplate apply:
  -c file
    	inventory file (default "talplate.yaml")
  -dry-run
    	add --dry-run to the commands
  -insecure
    	for nodes in maintenance mode
  -o directory
    	output directory of gen (default: as for gen)
```

Node names after the flags limit the output. Control planes are printed first.
Nothing is run. With `-insecure` the commands reach the node directly, without
`talosconfig` (a node in maintenance mode).

## upgrade

```
Usage of talplate upgrade:
  -c file
    	inventory file (default "talplate.yaml")
  -o directory
    	output directory of gen (default: as for gen)
```

Prints one `talosctl upgrade --nodes <address> --image <image>` for each node,
control planes first. It runs nothing on a node. The image is the installer image
of the **generated** config (`UnattendedInstallConfig`, or `machine.install`), so
run `gen` after changing a version. Its tag must be `talosVersion`; else nothing
is printed. It downloads `talosctl` like `gen` does; messages about that go to
standard error. Node names after the flags limit the output.

To upgrade: change the version in the inventory (and the image in the patch, if it
is written there separately), `talplate gen`, then run the printed commands **one
node at a time**. `talosctl upgrade` drains and reboots the node. It does not
change the rest of the machine config; use `apply` for that.

## talosctl

When the inventory has no `talosctl` key, `gen` and `gensecret` use, in this order:

1. `talosctl-<talosVersion>` next to the inventory;
2. a `talosctl` in `PATH`, if its version is exactly `talosVersion`;
3. else they **download** it from the
   [Talos releases](https://github.com/siderolabs/talos/releases) on GitHub to
   `talosctl-<talosVersion>` next to the inventory, about 120 MB, and add
   `/talosctl-v*` to the `.gitignore` there.

The file is kept only when its SHA-256 is the one in `sha256sum.txt` of the same
release. **Before every use** the file next to the inventory is checked again: a
changed file is not run. The checksum is remembered in your cache directory
(`talplate/<version>/` under `~/.cache` on Linux); a file with no remembered
checksum is checked against the release once, which needs the network. That finds a broken download; it does not protect against a release
that was changed on GitHub (signatures are not checked). `HTTPS_PROXY` is
honoured. To never download, set `talosctl`. `apply` never downloads.

## Inventory

Unknown keys are errors. Relative paths start at the directory of the inventory.

| Key | Required | Meaning; default |
|---|---|---|
| `schemaVersion` | yes | `1` |
| `clusterName` | yes | letters, digits, `.`, `_`, `-` |
| `endpoint` | yes | URL of the Kubernetes API, `https://...` |
| `talosEndpoints` | no | addresses of the Talos API for `talosconfig`; default: the control plane addresses |
| `talosVersion` | yes | version of `talosctl`, for example `v1.14.7` |
| `versionContract` | no | Talos version whose config format and defaults are generated (`talosctl gen config --talos-version`), for example `v1.11`; default: `talosVersion`. Not newer than `talosVersion`. For a cluster that was upgraded, keep the version it was **created** with. |
| `kubernetesVersion` | no | `vX.Y.Z`, for example `v1.37.1`; default: the one `talosctl` chooses, which **changes with `talosVersion`**. `gen` prints it. For a running cluster set it, and upgrade Kubernetes with `talosctl upgrade-k8s`. |
| `talosctl` | no | path or program name; default: chosen by talplate, see [talosctl](#talosctl) |
| `secretsFile` | yes | secrets bundle; may be encrypted with `sops` |
| `outDir` | no | where `gen` writes; default: `clusterconfig`. `.` writes next to the inventory. `-o` replaces it. |
| `vars` | no | your values for templates: see [vars](#vars) |
| `patches` | no | patch files for all nodes |
| `roles` | no | `controlplane` and `worker` only |
| `roles.*.patches` | no | patch files for the role |
| `nodes` | yes | at least one control plane |
| `nodes[].name` | yes | unique (case is ignored); names the output file. It is **not** the hostname unless a patch says so. |
| `nodes[].address` | yes | address of the node for `talosctl`, and of `talosconfig`; no two nodes may share it |
| `nodes[].role` | yes | `controlplane` or `worker` |
| `nodes[].mode` | no | for `talosctl validate`: `metal` (default), `cloud`, `container` |
| `nodes[].vars` | no | values for this node, in the same forms as `vars`; a key here replaces the same key of `vars` |
| `nodes[].patches` | no | patch files for this node |

`talosconfig` gets the control plane addresses as its default nodes.

A change needs only a new run of `gen`.

## vars

A mapping, or a list of mappings and files:

```yaml
vars:
  - "@./passwords.sops.yaml"
  - gateway: 192.0.2.1
```

- The list is merged from top to bottom; the later one wins. Only the top level is
  merged: a key replaces the whole earlier value.
- A file holds one YAML mapping. It is **never** a template, so a password with
  `{{` in it is safe. Its path starts at the
  inventory directory; the `@` is optional.
- A file encrypted with `sops` is decrypted. It is recognised by its content, not
  its name, so **a file you forgot to encrypt is read without a warning**.
- Nested values are reached with dots: `{{ .Vars.secrets.password }}`.
- Values that are secret end up in `clusterconfig/`, and `talosctl` may quote a
  patch in an error message.

## Templates in the inventory

Everything in `talplate.yaml` **outside the `vars` block** is a Go template, above
the block and below it, with the sprig functions. It sees only `.Vars`, the
cluster `vars`:

```yaml
vars:
  - "@./passwords.sops.yaml"
  - network: "192.0.2"
    vip: "{{ .Vars.network }}.250"
    mtu: !!int "{{ sub 1500 50 }}"

endpoint: https://{{ .Vars.vip }}:6443
nodes:
  - name: cp-1
    address: {{ .Vars.network }}.91
```

- `vars` is a key at the start of a line. It is read first.
- Inside `vars` a string value may be a template. It **must be quoted**, and it
  sees only what is declared above it. The result is a string; `!!int` and
  `!!bool` make it a number or a boolean, and anything else is an error.
- Outside `vars` no quotes are needed: YAML is read after rendering.
- The `vars` of a node are rendered with the rest of the file, with the cluster
  `vars`. A node cannot use its own `vars` in the inventory, only in patches.
- A name that does not exist is an error.
- `{{` in a comment outside `vars` is rendered too.
- An editor may call such a file invalid YAML.

## Patch files

Order: base config of the role, `patches`, `roles.<role>.patches`,
`nodes[].patches`. The later one wins. How lists and documents merge is decided
by [talosctl](https://docs.siderolabs.com/talos/v1.14/configure-your-talos-cluster/system-configuration/patching).

- Only strategic merge patches. JSON patches are refused.
- A patch that renders to nothing (or only comments) is left out.
- A file encrypted with `sops` is decrypted before it is rendered.
- A leading `@` in a path is ignored.
- Inline patches and `${VAR}` substitution are not supported.

## Secrets in messages

Error messages are cleaned before they are printed: values from `sops`-encrypted
files and from the secrets bundle, and `vars` whose key looks secret (`pass`,
`token`, `secret`, `key`, `auth`, `credential`), are replaced by `<redacted>`; so
are the values that a YAML or `talosctl` message quotes. This lowers the risk and
does not remove it: **a secret with another key name, in a file that is not
encrypted, or shorter than 6 characters can still appear**.

## Templates

Go [text/template](https://pkg.go.dev/text/template) with the
[sprig](https://masterminds.github.io/sprig/) functions. A name that does not
exist is an error. To test for an optional variable:
`{{ if hasKey .Vars "x" }}`.

Only the repeatable functions of sprig are there. These are **not defined**, and a
template that uses one fails with "function ... not defined": `env`, `expandenv`
(the environment of the process), `getHostByName` (DNS), `now`, `date`,
`dateInZone`, `dateModify`, `date_in_zone`, `date_modify`, `htmlDate`,
`htmlDateInZone` (the clock), `randAlphaNum`, `randAlpha`, `randAscii`,
`randNumeric`, `randBytes`, `uuidv4` (random values). So a template cannot read
the environment of a CI job, and the same inventory gives the same configs. A
template is still code: it can use anything else in sprig, so do not render
patches you have not read.

| Name | Value |
|---|---|
| `.ClusterName`, `.Endpoint` | from the inventory |
| `.Node.Name`, `.Node.Address`, `.Node.Role` | this node |
| `.Vars.<key>` | [vars](#vars) with the node's `vars` on top |
| `.Docs.<Kind>.<field>` | a document of the base config of the role, before any patch. Kinds that appear twice are left out, and so is the v1alpha1 document. |
| `.MachineConfig.MachineType` | the role (name used by talhelper) |
| `.ClusterConfig.ClusterName` | the cluster name (name used by talhelper) |

No other talhelper names exist.
