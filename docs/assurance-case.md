# Assurance case

The claim: used as documented, `talplate` does not add a way to read or change a
cluster that `talosctl` and the files do not already give.

## Threats and trust boundaries

See the [threat model](threat-model.md). The boundaries: the files of a cluster
directory (trusted as code), the programs `talosctl` and `sops`, one HTTPS
download from GitHub, and the output directory.

## Secure design principles

| Principle | Here |
|---|---|
| economy of mechanism | no server, no network protocol of its own, no cryptography of its own |
| fail-safe defaults | nothing is written unless every node validates; stale configs print no commands; unknown inventory keys and template names are errors |
| complete mediation | a downloaded `talosctl` is checked before every use |
| least privilege | runs as the user; CI jobs have read-only permissions except the release |
| open design | all of it is public |
| psychological acceptability | commands that change nodes are printed, not run |

## Common weaknesses countered

- Input: strict YAML decoding; names, addresses and versions are checked; names
  that become file names allow no path separators.
- Command injection: programs are run with argument lists, no shell; printed
  commands are quoted.
- Overwriting files: output is replaced atomically; in a directory with files of
  the user only listed files are replaced.
- Secrets exposure: modes, `.gitignore`, redaction, removal of temporary files.
- Memory safety: Go, no cgo (`CGO_ENABLED=0`).

## Hardening

Static binary built with `-trimpath`, reproducible; Go runtime protections; the
only network client uses HTTPS with the default certificate checks of Go.

## Known gaps

One maintainer; Talos release signatures are not checked; tests run on Linux only.
