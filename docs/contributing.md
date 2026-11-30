# Contributing

Build:

    make build

The binary is `build/talplate`.

Test. This needs a `talosctl` v1.14.7, `sops` and `age-keygen`; a missing one
fails the tests, nothing is skipped:

    make test TALOSCTL=/path/to/talosctl

It ends with one line for each result file in `build/`:

    build/<name>.xml: <n> tests, 0 failures, 0 errors, 0 skipped

The first run downloads `gotestsum`. Add `GOTESTFLAGS=-race` for the race
detector.

CI (`.github/workflows/ci.yml`) runs the same on Linux with a release of each
minor from 1.6 to 1.14. A new `talosctl` version there needs the SHA-256 of its
`talosctl-linux-amd64` from the release page.

A new inventory key, flag or message needs its line in `docs/` in the same
change; tests check that.

A release: set the version and date in `CHANGELOG.md` (`## X.Y.Z - date`), get it
to `main`, then push the tag `vX.Y.Z`. `.github/workflows/release.yml` runs the
CI tests, builds (`make dist`), signs and publishes; it stops when the tag is not
on `main` or the changelog has no section for it.
