# Verify a release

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
one fails (`tools/provenance`).

What was run, on 2026-12-19, on the files of v0.3.0 for linux/amd64: `sha256sum -c`
(OK for the binary, the SBOM and the VEX file), `gh attestation verify` with and
without `--bundle` (exit code 0), and `talplate version` (`talplate v0.3.0`). **Not
run**: the other three binaries, and the signature of `SHA256SUMS` with `cosign`.

The SBOM, the VEX file and `LICENSE` are part of the releases after 0.2.1. The
version tags are not signed.
