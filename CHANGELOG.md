# Changelog

## Unreleased

- CI: the shared workflows of `zystem/ci` are on v0.1.5 (was v0.1.3). The changes in v0.1.4 and
  v0.1.5 are in `release-program.yml` and the nim-analyzer step, which this repository does
  not use; the program is the same.

## 0.3.4 - 2026-12-28

- **Packages.** The release carries a deb, an rpm and an AppImage of the linux/amd64 and
  linux/arm64 binaries (`packaging/nfpm.yaml`, `packaging/appimage/`; `packages:` in
  `release.yml`), made by `release-go` of `zystem/ci` from the same bytes as the archive,
  attested and listed in `SHA256SUMS` ([verify](docs/verifying-releases.md#packages)).
  The program is the same as 0.3.3. Run before the release on a laptop (linux/amd64,
  version 0.0.0, the tool `package.py` of `zystem/ci` v0.1.3): the deb (control data and
  the file list read with `dpkg-deb`) and the rpm were made. The AppImage, the rpm read or
  installed, and arm64 were not run before the release (the AppImageLauncher of that laptop
  took over `appimagetool`); the release job made all of them. What was run on the released
  files is in `docs/verifying-releases.md`.
- CI: the weekly fuzz job on GitHub is removed. The long run is on CiNim (10800 seconds a
  week, corpus kept between runs; first run 2026-12-26: 8 targets, 0 crashes). The run of 300
  seconds on every pull request stays a required check. The shared workflows are on
  `zystem/ci` v0.1.3, and so is the release.

## 0.3.3 - 2026-12-25

- **Error messages hide overlapping secrets completely.** When two known secrets overlapped
  in a message (the end of one was the start of the other), the longer one was cut out
  and a part of the other stayed in the text. All matches are now found in the original
  message, joined where they overlap, and masked once (found by the long fuzz run of
  `FuzzRedact` on Buildbot). Nothing else in the program changes.
- The release is built by `release-go` of `zystem/ci` v0.1.2 (0.3.2: v0.1.1). Verify as
  for 0.3.2 (`docs/verifying-releases.md`).
- Removed `tools/provenance` and `make dist`: the shared workflow `release-go` does what
  they did.
- CI: the shared workflows are on `zystem/ci` v0.1.2; the CodeQL `init` and `analyze`
  steps move together and Dependabot updates them in one pull request; the downloads of
  `talosctl` and `sops` are repeated on a temporary error (the checksum is still checked).
- Docs: fuzzing on CiNim and the state of the weekly run (`docs/fuzzing.md`).

## 0.3.2 - 2026-12-20

- `talplate version` also prints the commit: `talplate v0.3.2 (commit <sha>)`. A build
  that was not made for a release prints `(devel)` and `unknown`.
- **The release is built by the shared workflow `release-go` of `zystem/ci`** (v0.1.1):
  each platform is built twice and the bytes must match, then the provenance bundles
  (`<binary>.intoto.jsonl`), an SPDX and a CycloneDX SBOM, the OpenVEX document and the
  signed `SHA256SUMS` are made in one job. Verify with `--signer-workflow
  zystem/ci/.github/workflows/release-go.yml`; see `docs/verifying-releases.md`. The
  release also carries `talplate-<tag>.spdx.json`.
- CI calls the shared workflows of `zystem/ci` for `govulncheck`, `golangci-lint`, the
  DCO check, Scorecard and the fuzz run of a pull request (`tools/fuzz.py`, 300 s).
- `tools/fuzz.py`, the one entry point for fuzzing, with `--cache`.

## 0.3.1 - 2026-12-20

No change of the program. The release tag is signed for the first time.

- **The tag `v0.3.1` is signed** with the maintainer's SSH key; how to check it is in
  `docs/verifying-releases.md`. Earlier tags are not signed.
- `docs/verifying-releases.md`: what was run on 0.3.0, and what `gh attestation verify`
  prints without a terminal.
- README: the OpenSSF Best Practices and Scorecard badges.

## 0.3.0 - 2026-12-17

- **Templates are hermetic**: sprig's `env`, `expandenv`, `getHostByName`, the date
  functions (`now`, `date`, ...) and the random ones (`randAlphaNum`, `uuidv4`, ...)
  are no longer defined. A template that used one fails with "not defined".
- `golangci-lint` v2.16.0 in CI (`.golangci.yml`, `make golangci`); `Generate` and the
  inventory check are split into smaller functions, no change of behaviour.
- Security policies: the Scorecard checks that are accepted below 10, with reasons.
- Fuzz targets for the inventory, the patch templates, the base config, the release
  checksums, the talosconfig and the redaction of errors; a weekly long run in CI.
- Releases carry the build provenance of each binary as `<binary>.intoto.jsonl`; the
  release job verifies every binary with `gh attestation verify` and fails if it fails.
- The checksum of a downloaded `talosctl` is read strictly: a SHA-256 in hex, then a space
  or a tab, then the file name (found by the fuzz run on this release).
- Scorecard and a daily `govulncheck` run; Go toolchain 1.27.5.
- Releases carry `LICENSE`, an SBOM (CycloneDX) and an OpenVEX document.
- Project documents: contributing, governance, conduct, roadmap, architecture,
  threat model, assurance case, security policies, verification, upgrading.
- CI: `staticcheck`, a coverage limit, CodeQL, a sign-off check; Dependabot.

## 0.2.1 - 2026-12-01

- SIGHUP and SIGQUIT also remove the temporary secrets; a closed output pipe no
  longer kills a run before that.
- The `talosctl` next to the inventory is checked against its release before it
  is run.
- `golang.org/x/crypto` updated; `govulncheck` runs in CI. `SECURITY.md`.

## 0.2.0 - 2026-12-01

- `kubernetesVersion` is optional; without it `talosctl` chooses and `gen` says
  which version it chose.

## 0.1.0 - 2026-12-01

First release, built with Go 1.27.

- `gen`, `gensecret`, `apply`, `upgrade`. `apply` and `upgrade` only print commands.
- Talos 1.6 and later; no Talos Go libraries, all of the config is made by `talosctl`.
- One inventory per cluster, patch templates for all nodes, a role and a node.
- The inventory outside `vars` is a template; `vars` takes values and files, also
  encrypted with `sops`.
- `versionContract` keeps the config format of a cluster made with an older Talos.
- A missing `talosctl` is downloaded and checked against `sha256sum.txt`.
- Error messages hide secrets; a secrets bundle in clear text is warned about;
  `apply` and `upgrade` refuse configs older than their inputs.
