# Changelog

## Unreleased

- Talos 1.6 and later (before: 1.14 and later). Old releases download too
  (`sha256sum.txt` with `_out/` names).
- `gen` and `gensecret` warn about a secrets bundle in clear text and show how to
  encrypt it.
- A missing secrets bundle names the likely files and does not lead with
  `gensecret`.
- First version: `gen`, `gensecret`, `apply`, `upgrade`; inventory schema 1; Talos 1.14.
- `versionContract` keeps the config format of clusters created with an older Talos.
- `vars` takes files, also encrypted with `sops`.
- Error messages hide secrets; `apply` and `upgrade` refuse configs older than
  their inputs.
- `outDir`, also the directory of the inventory.
- A missing `talosctl` is downloaded and checked against `sha256sum.txt`.
- The inventory outside `vars` is a template; values in `vars` too, with `!!int` and `!!bool`.
