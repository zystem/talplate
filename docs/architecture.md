# Architecture

## Actors

| Actor | What it is |
|---|---|
| operator | the person or CI job that runs `talplate` and later the printed commands |
| `talplate` | one program, no server, no state besides the files below |
| `talosctl` | does all that knows the config: secrets, base configs, patches, validation |
| `sops` | decrypts and encrypts files, when they are encrypted |
| GitHub | where a missing `talosctl` and its checksum come from |
| nodes | machines of the cluster; `talplate` never connects to them |

## Actions

```
operator ──runs──► talplate ──reads──► inventory, patches, vars, secrets bundle
                      │
                      ├──► sops          decrypt
                      ├──► talosctl      gen config, machineconfig patch, validate
                      ├──► GitHub        download and check talosctl (only if none is there)
                      │
                      └──writes──► clusterconfig/ (configs, talosconfig, .talplate.sum)
operator ──runs the printed commands──► talosctl ──► nodes
```

1. The inventory is read: `vars` first, then the rest as a template.
2. `talosctl` writes the base configs from the secrets bundle.
3. For each node the patches are rendered, applied in order and validated.
4. Nothing is written unless every node passes.
5. `apply` and `upgrade` print commands, only for configs that are up to date.

Why it is built this way: [design](design.md).
