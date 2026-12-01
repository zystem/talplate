# Threat model

## What is worth protecting

- The secrets bundle and the generated files: they give full control of a cluster.
- Passwords in patches and `vars`.
- The integrity of the configs: a wrong config can break or take over a node.
- The programs that run: `talplate`, `talosctl`.

## Who and how

| Threat | What counters it | What is left |
|---|---|---|
| secrets committed to git | generated files are listed in `.gitignore` before they are written; a bundle in clear text is warned about | a user can encrypt nothing and add it all |
| secrets in logs of CI | error messages hide known secrets | a secret with another name, short or unencrypted can show |
| secrets left on disk | temporary directory 0700, removed also on signals; outputs 0600 | SIGKILL or power loss leave them |
| another user of the machine | file modes | root sees everything |
| a changed or planted `talosctl` | checked against the SHA-256 of its release before use | `talosctl:` and `PATH` are trusted; the checksum is not a signature |
| a changed `talplate` release | Sigstore signature, build attestation | only if the user checks them |
| a hostile inventory or template | none: they are code | do not run `gen` on files you have not read |
| a vulnerable dependency | `govulncheck`, Dependabot, CodeQL | unknown vulnerabilities |
| a hostile change of this repository | pull requests with checks, one maintainer | the maintainer's account |
| configs older than their inputs are applied | `.talplate.sum` | environment variables are not part of it |

## Out of scope

The security of Talos, of `talosctl`, of `sops`, of the network to the nodes and
of the machine that runs `talplate`.
