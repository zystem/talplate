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
The files of release 0.3.4 for linux/amd64 and linux/arm64 are `talplate_0.3.4_<arch>.deb`
(`amd64`, `arm64`), `talplate-0.3.4-1.<cpu>.rpm` (`x86_64`, `aarch64`) and
`talplate-0.3.4-<cpu>.AppImage`, each with its `.intoto.jsonl`.

Run on 2026-12-28 on the files of v0.3.4, downloaded from the release: `sha256sum -c
SHA256SUMS` (OK for all 14 files), `gh attestation verify --signer-workflow ... --bundle`
(exit code 0 for the 4 binaries and the 6 packages), `cosign verify-blob` of `SHA256SUMS`
(`Verified OK`). The binary inside the amd64 deb has the SHA-256 of `talplate-linux-amd64`;
the binaries inside both AppImages (unpacked with `unsquashfs` at the offset after the ELF
sections, without running the AppImage) are those of `talplate-linux-amd64` and
`talplate-linux-arm64`. In a Debian container the amd64 deb installed with `apt-get install`,
`talplate version` printed `talplate v0.3.4 (commit 2260b2a4c41d904ef0cc5e69d542d965c8b430ce)`
and `apt-get remove` took the file away. In a Fedora container the amd64 rpm was read with
`rpm -qpl` and `rpm -qpi`, installed with `dnf`, ran the same, and `dnf remove` removed it.
The unpacked `AppRun` of the amd64 AppImage printed the same version in a container.
Run on 2026-12-29 on the same files, copied (after `sha256sum -c`, OK for each) to two
hosts without root-owned changes; the temporary folders were removed. On a Raspberry Pi
(Debian 13, aarch64, FUSE present): `talplate-linux-arm64 version` printed the version above;
the arm64 AppImage started as an AppImage and with `--appimage-extract-and-run` printed the
same version, exit code 0; the arm64 deb was read with `dpkg-deb -I` and `-c` (Architecture:
arm64, `/usr/bin/talplate` and `LICENSE`), unpacked with `dpkg-deb -x`, and its binary has the
SHA-256 of `talplate-linux-arm64` and prints the same version. On an AlmaLinux 10.2 host
(x86_64, no `fusermount`): the amd64 AppImage printed the same version both ways, exit code
0, but the plain start first wrote `No suitable fusermount binary found on the $PATH` and
continued without FUSE; the amd64 rpm was read with `rpm -qpi` and `rpm -qpl`, unpacked with
`rpm2cpio`, and its binary has the SHA-256 of `talplate-linux-amd64` and prints the same version.
On 2026-12-30, on the same host with `fuse3` installed (`fusermount3`), the amd64 AppImage (SHA-256
checked) started through FUSE: `talplate version` printed the same version, exit code 0, with no
fusermount message, and `--appimage-mount` showed the image mounted under `/tmp/.mount_*`.
On 2026-12-30 the packages were installed on the same hosts and removed again: on the
Pi `apt-get install ./talplate_0.3.4_arm64.deb` (`dpkg -s` showed `install ok installed`,
`talplate version` printed the same version, `LICENSE` was in `/usr/share/doc/talplate/`),
then `apt-get remove` took `/usr/bin/talplate` away; on the AlmaLinux host `dnf install
./talplate-0.3.4-1.x86_64.rpm` (`rpm -q` showed the package with the two files, `talplate
version` printed the same version), then `dnf remove` took it away.
**Not run**: the arm64 rpm (no `rpm` on the Pi, no arm64 host with one); the darwin binaries
(the arm64 one was only identified as a Mach-O file).

## The tag

Release tags are signed with the maintainer's SSH key, **from the first release made
after 0.3.0**. The tags up to and including v0.3.0 are not signed, and a tag cannot be
changed afterwards (the repository's rules forbid it). The keys of the two maintainers are in
[`docs/allowed_signers`](allowed_signers), one line each (the owner's, and the second maintainer's
with the principal `*`, which accepts the key for any signer name, and `namespaces="git"`, so the key is
accepted for git signatures only). Check the tag with it, from a
checkout of this repository:

    git -c gpg.ssh.allowedSignersFile=docs/allowed_signers tag -v vX.Y.Z
    Good "git" signature for 10708003+zystem@users.noreply.github.com with ED25519 key SHA256:lW4afK66UsIcTD4xXiwz2vutEsLvEYqYk+pTx+MuPHo

The fingerprint of the owner's key is the one above; the second maintainer's is
`SHA256:CJ6sDaGpNVxXxgfEprcfe2dzmDGtEaJmmhc2vsnVSgU`. The command ends with the tag's own text
after that line (cut here). Run on 2026-12-28 on the published tag v0.3.4 with this file (the
output above; the owner's key). The format of her line (`namespaces="git"`) was run on 2026-12-28 with a throwaway key: a tag signed with it
passed, and the same key listed for the namespace `file` did not. **Not run**: a tag signed with the second maintainer's key, so
that line is not checked; check the first tag of hers before it is relied on. Without a
checkout, put the line of the key you need into a file and pass that file instead.
GitHub shows "Verified" for a tag only when the key is also added to the maintainer's
account as a signing key; the check above does not depend on that.
