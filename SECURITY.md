# Security

## Supported versions

The latest release. Fixes are not made for older ones.

## Report a vulnerability

Use **Report a vulnerability** on the
[Security tab](https://github.com/zystem/talplate/security) of the repository.
Do not open a public issue for it. Never attach real secrets, inventories or
machine configs; a reproduction with a new `gensecret` bundle is enough.

This is a project of one maintainer. There is no promised answer time.

## What talplate trusts

- **The inventory and the templates are code.** `talosctl:` names a program that
  is run, and templates can read your environment (`env`). Do not run `gen` on a
  directory you have not read.
- A `talosctl` named by `talosctl:` or found in `PATH` is run as it is.
- A `talosctl` that talplate downloads, or finds next to the inventory, must have
  the SHA-256 of its release before it is run. The checksum comes from the same
  GitHub release; signatures of Talos releases are not checked.
- `sops` is taken from `PATH`.

## What talplate protects, and how far

- Decrypted secrets are written to a temporary directory (mode 0700) and removed
  when the run ends, also after SIGINT, SIGTERM, SIGHUP and SIGQUIT. **After
  SIGKILL or a power cut they stay** in the temporary directory.
- Generated files have mode 0600 and are listed in `.gitignore` before they are
  written. They hold the keys of the cluster in clear text.
- Error messages hide known secrets. This lowers the risk and does not remove it:
  see [the reference](docs/reference.md#secrets-in-messages).
- A secrets bundle in clear text is only warned about.

## Releases

Built by GitHub Actions and signed with Sigstore: see
[Install](README.md#install). `govulncheck` runs in CI.
