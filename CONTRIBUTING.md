# Contributing

- **Bugs and ideas**: open an [issue](https://github.com/zystem/talplate/issues).
  **Security problems**: not in an issue; see [SECURITY.md](SECURITY.md).
- **Never attach real secrets**, inventories or machine configs of a cluster. A
  reproduction with a new `talplate gensecret` bundle is enough.
- **Changes** come as pull requests to `main`. All checks must pass.

## Build and test

    make build

The binary is `build/talplate`. The tests need a `talosctl` (v1.6 or later),
`sops` and `age-keygen`; a missing one fails them, nothing is skipped:

    make test TALOSCTL=/path/to/talosctl

It ends with one line for each result file in `build/`:

    build/<name>.xml: <n> tests, 0 failures, 0 errors, 0 skipped

The first run downloads `gotestsum`. `GOTESTFLAGS=-race` adds the race detector.
Also: `make lint` (staticcheck), `make vuln` (govulncheck),
`make cover TALOSCTL=...` (at least 80 % of the statements).

## When and how the tests run

- **By you, before a pull request**: `make test` and `make lint`.
- **Automatically**, on every pull request and push to `main`
  (`.github/workflows/`): the tests with a `talosctl` of each minor release from
  1.6 to 1.14 (one of them with the race detector and the coverage limit),
  `staticcheck`, `govulncheck`, CodeQL (also weekly) and the DCO check.
- A release (a tag) runs the same tests before it publishes anything.

## Requirements for a change

- **Tests**: new functionality comes with tests in the automatic suite, and a fix
  comes with a test that fails without it. This is required; a major change
  without tests is not merged.
- **Coding standard**: [Effective Go](https://go.dev/doc/effective_go) and the
  [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments). `gofmt`,
  `go vet` and `staticcheck` are enforced: a failure fails the build.
- **No Talos Go libraries**: what knows the config schema is `talosctl`.
- **Documents** change with the code: a new inventory key, flag or message needs
  its line in `docs/`; tests check that. User-visible changes go to
  `CHANGELOG.md`.
- **Dependencies**: see [docs/security-policies.md](docs/security-policies.md).
- A new `talosctl` version in CI needs the SHA-256 of its `talosctl-linux-amd64`
  from the release page.

## Sign-off (DCO)

Every commit carries a `Signed-off-by: Name <email>` line (`git commit -s`) with
the address of its author. It says that you have the right to submit the work
under the project's license, as in [DCO.md](DCO.md). The `dco` workflow checks
every commit of a pull request. Commits made before this rule are not signed off.

## Releases

Set the version and date in `CHANGELOG.md` (`## X.Y.Z - date`), get it to `main`,
then push a **signed** annotated tag `vX.Y.Z` (`git tag -m "vX.Y.Z" vX.Y.Z` with
`gpg.format ssh`, `user.signingkey` set to your public key and `tag.gpgsign true`;
check it with `git tag -v vX.Y.Z` before you push, see
[verifying releases](docs/verifying-releases.md#the-tag)).
`.github/workflows/release.yml` runs the tests, then
calls the shared workflow `release-go` of `zystem/ci`, which checks that the tag is on `main`,
builds, signs and publishes;
it stops when the changelog has no section for the tag.

By contributing you agree that your work is under the [MIT license](LICENSE).
Conduct: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). Roles:
[GOVERNANCE.md](GOVERNANCE.md). Plans: [docs/roadmap.md](docs/roadmap.md).
