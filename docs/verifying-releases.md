# Verify a release

Releases up to 0.3.1 were built by `.github/workflows/release.yml` of this repository;
the next release is built by the shared workflow `release-go` of `zystem/ci` (see
[the next releases](#releases-built-by-release-go)). This part is for the releases up to 0.3.1.

A release is built and signed by `.github/workflows/release.yml` with
[Sigstore](https://www.sigstore.dev/); there is no long-lived key. It carries the
binaries, `LICENSE`, the SBOM `talplate.cdx.json` (CycloneDX), the VEX document
`talplate.openvex.json`, `SHA256SUMS` and its signature.

Integrity and the identity of who built it, with `cosign` (set `V` to the release):

    V=vX.Y.Z
    cosign verify-blob --bundle SHA256SUMS.sigstore.json \
      --certificate-identity "https://github.com/zystem/talplate/.github/workflows/release.yml@refs/tags/$V" \
      --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
    Verified OK

Then the files against the checksums:

    sha256sum --ignore-missing -c SHA256SUMS
    talplate-linux-amd64: OK

Where a binary was built, with the GitHub CLI. This is the signed build
provenance of GitHub artifact attestations, SLSA Build L2: the build runs in this
repository's own workflow, so the level is **not** L3.

    gh attestation verify talplate-linux-amd64 --repo zystem/talplate

The releases after 0.2.1 also carry the same bundle next to each binary, as
`talplate-linux-amd64.intoto.jsonl`; verify without a network lookup of the
attestation with `--bundle`:

    gh attestation verify talplate-linux-amd64 --repo zystem/talplate \
      --bundle talplate-linux-amd64.intoto.jsonl

Run in a terminal, `gh attestation verify` prints a list of what it checked and
ends with the exit code 0. Without a terminal (a pipe, a script) it prints
nothing and the exit code is the answer. To read the result as data, ask for JSON:

    gh attestation verify talplate-linux-amd64 --repo zystem/talplate \
      --bundle talplate-linux-amd64.intoto.jsonl --format json

The fields that matter, for `talplate-linux-amd64` of v0.3.0 (checked 2026-12-19;
the JSON is cut to these fields):

    subjectAlternativeName  https://github.com/zystem/talplate/.github/workflows/release.yml@refs/tags/v0.3.0
    issuer                  https://token.actions.githubusercontent.com
    sourceRepositoryRef     refs/tags/v0.3.0
    predicateType           https://slsa.dev/provenance/v1
    subject                 talplate-darwin-amd64, talplate-darwin-arm64,
                            talplate-linux-amd64, talplate-linux-arm64

The release job runs this check on each of its binaries and fails the release if
one fails (`tools/provenance`, removed after 0.3.1; the shared workflow does it now).

What was run, on 2026-12-19, on the files of v0.3.0 for linux/amd64: `sha256sum -c`
(OK for the binary, the SBOM and the VEX file), `gh attestation verify` with and
without `--bundle` (exit code 0), and `talplate version` (`talplate v0.3.0`). **Not
run**: the other three binaries, and the signature of `SHA256SUMS` with `cosign`.

Run on 2026-12-20 on the files of v0.3.1 for linux/amd64: `sha256sum -c` (OK for the
binary, the SBOM and the VEX file), `gh attestation verify --bundle` (signer
`release.yml@refs/tags/v0.3.1`, predicate `slsa.dev/provenance/v1`), `cosign verify-blob`
of `SHA256SUMS` (`Verified OK`) and `talplate version` (`talplate v0.3.1`). For the
other three binaries only the existence of one attestation each was checked, through
the GitHub API; the files were not downloaded.

The SBOM, the VEX file and `LICENSE` are part of the releases after 0.2.1.

## Releases built by release-go

From the release after 0.3.1 the build, the signature and the attestations are made in one
job of the shared workflow `release-go` of `zystem/ci` (`.github/workflows/release.yml` of
this repository only calls it). The release carries, for each of linux/amd64, linux/arm64,
darwin/amd64 and darwin/arm64, `talplate-<os>-<arch>` and `talplate-<os>-<arch>.intoto.jsonl`,
and `LICENSE`, an SPDX SBOM (`talplate-<tag>.spdx.json`), a CycloneDX SBOM
(`talplate.cdx.json`), the OpenVEX document (`talplate.openvex.json`), `SHA256SUMS` and
`SHA256SUMS.sigstore.json`. Verify the build provenance with:

    gh attestation verify talplate-linux-amd64 --repo zystem/talplate \
      --signer-workflow zystem/ci/.github/workflows/release-go.yml

and the SBOMs with `--predicate-type https://spdx.dev/Document/v2.3` (SPDX) and
`--predicate-type https://cyclonedx.org/bom` (CycloneDX). Release 0.3.2 was the first one built
this way. Add `--bundle talplate-linux-amd64.intoto.jsonl` to verify without a network
lookup. The certificate of each binary names `zystem/ci/.github/workflows/release-go.yml`
at the commit that `release.yml` pins, and the tag as the ref. For v0.3.3 (the commit is
v0.1.2 of `zystem/ci`; v0.3.2 shows `cb5dca89…`, v0.1.1):

    subjectAlternativeName  https://github.com/zystem/ci/.github/workflows/release-go.yml@39804df978e2027b9e4b13363166f47f346b7f17
    issuer                  https://token.actions.githubusercontent.com
    sourceRepositoryRef     refs/tags/v0.3.3
    predicateType           https://slsa.dev/provenance/v1

The signature of `SHA256SUMS`, for any release made this way:

    cosign verify-blob --bundle SHA256SUMS.sigstore.json \
      --certificate-identity-regexp '^https://github.com/zystem/ci/\.github/workflows/release-go\.yml@' \
      --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
    Verified OK

Run on 2026-12-20 on the files of v0.3.2, downloaded from the release: `sha256sum -c
SHA256SUMS` (OK for the 4 binaries, `LICENSE`, the SPDX and CycloneDX SBOMs and the VEX
file), `gh attestation verify --signer-workflow ... --bundle` (exit code 0 for all four
binaries), the same without `--bundle` and the CycloneDX predicate for linux/amd64 (the
fields above), `cosign verify-blob` of `SHA256SUMS` (`Verified OK`), and `talplate version`
for linux/amd64 (`talplate v0.3.2 (commit 8364cd9f27c63c082217f82a799d2c70b27abb5f)`). The
maintainers of `zystem/ci` checked the SPDX and CycloneDX attestations of all four binaries
the same day. **Not run**: the two darwin binaries were not started, and the SLSA level is
Build L2: it is not checked that the build steps cannot be changed by this repository's own
steps.

Run on 2026-12-25 on the files of v0.3.3, downloaded from the release (the first release
built with `release-go` v0.1.2): `sha256sum -c SHA256SUMS` (OK for the 4 binaries, `LICENSE`,
the SPDX and CycloneDX SBOMs and the VEX file), `gh attestation verify --signer-workflow ...
--bundle` (exit code 0 for all four binaries; the first try for linux/amd64 failed with
"public good verifier is not available", a network error while it started, and the repeat
passed), the same without `--bundle` for linux/amd64 with the fields above, with the SPDX
and with the CycloneDX predicate (exit code 0), `cosign verify-blob` of `SHA256SUMS`
(`Verified OK`), `git tag -v v0.3.3` (`Good "git" signature` with the key above) and
`talplate version` for linux/amd64 (`talplate v0.3.3 (commit 08367839e8de3bdf05e6f9cd2dc030eebca1c3d0)`).
**Not run**: the two darwin binaries were not started, and the SLSA level is still Build L2.

## Packages

From the first release that has them, each of linux/amd64 and linux/arm64 also has a
`.deb`, an `.rpm` and an `.AppImage`, made by `release-go` from the same binary bytes as
`talplate-linux-<arch>` (copied, never built again; the job builds each package twice and
fails if the two are not the same bytes). Each package is a release file with its own
`.intoto.jsonl`, a line in `SHA256SUMS` (signed by `SHA256SUMS.sigstore.json`) and a
provenance attestation. Verify one like a binary:

    gh attestation verify talplate_<version>_amd64.deb --repo zystem/talplate \
      --signer-workflow zystem/ci/.github/workflows/release-go.yml
    sha256sum --ignore-missing -c SHA256SUMS

The package is a different file from the binary, so its SHA-256 differs; the binary inside
it is the one of the archive: `dpkg-deb -x talplate_<version>_amd64.deb out` then
`sha256sum out/usr/bin/talplate` gives the line of `talplate-linux-amd64` in `SHA256SUMS`.
**Not run** on a release of talplate: there is none yet. What was run for the files
(`packaging/`) is in the changelog.

## The tag

Release tags are signed with the maintainer's SSH key, **from the first release made
after 0.3.0**. The tags up to and including v0.3.0 are not signed, and a tag cannot be
changed afterwards (the repository's rules forbid it). Put the key in a file of allowed
signers, then check the tag:

    echo '10708003+zystem@users.noreply.github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHPp5WWSw0xFjlzPEtln90NY8dc7MUvkun/14yTINPM/' > allowed_signers
    git -c gpg.ssh.allowedSignersFile=allowed_signers tag -v vX.Y.Z
    Good "git" signature for 10708003+zystem@users.noreply.github.com with ED25519 key SHA256:lW4afK66UsIcTD4xXiwz2vutEsLvEYqYk+pTx+MuPHo

The fingerprint is the one of the key above. The command ends with the tag's own text
after that line (cut here). The signature was checked on 2026-12-19 on a local test
tag with this key; **not run** on a published tag, because none is signed yet.
GitHub shows "Verified" for a tag only when the key is also added to the maintainer's
account as a signing key; the check above does not depend on that.
