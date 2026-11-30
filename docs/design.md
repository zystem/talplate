# Why talplate is built this way

talhelper builds configs with the Talos Go libraries, so each Talos release needs
a new build of it. talplate leaves everything that knows the config schema to a
`talosctl` binary and only reads its own inventory, renders templates and orders
patches.

## Who does what

| talplate | talosctl |
|---|---|
| read the inventory, check its own schema | `gen secrets`, `gen config --with-secrets` |
| render patch templates per node | `machineconfig patch` |
| order the patches | `validate --strict` |
| decrypt SOPS files (calls `sops`) | `config endpoint`, `config node` |
| write the output, print apply commands | |

## Order of patches

Cluster, role, node: the more specific one wins. talhelper v3.1.17 applies global
patches after node patches (`pkg/generate/config.go`), so there the global value
wins. Someone who moves from talhelper must check values that are set in both.

## Templates without Talos types

talhelper hands templates the v1alpha1 structure. In 1.14 most of it is empty.
talplate builds the data from the inventory and from the base config read as plain
YAML, so no Talos type is compiled in.

## Binary and format are two settings

`talosVersion` is the `talosctl` that does the work. `versionContract` is the
config format it writes. An upgraded cluster keeps its old format, so one setting
for both would force a rewrite of working patches.

## Rules learned from talosctl 1.14.7

| Behaviour | Consequence |
|---|---|
| `machineconfig patch` succeeds, `validate` then reports conflicts | validate is never optional |
| the base has `HostnameConfig` with `auto: stable`; adding `hostname` fails validation | the patch needs `auto: "off"` |
| a patch file with only comments fails with "JSON6902 patches are not supported" | drop empty renders |
| JSON patches (RFC 6902) are refused | not supported |
| a control-plane document in a worker config fails validation | put it in the control plane patch |
| legacy fields conflict with the new documents | see [migrate](migrate.md) |
| the same secrets give identical controlplane.yaml and worker.yaml; talosconfig differs each time | do not rewrite talosconfig without need |
| `--talos-version v1.13.0` gives the old single-document form | always pass the real version |

