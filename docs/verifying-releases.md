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

Where a binary was built, with the GitHub CLI:

    gh attestation verify talplate-linux-amd64 --repo zystem/talplate

The SBOM, the VEX file and `LICENSE` are part of the releases after 0.2.1. The
version tags are not signed.
