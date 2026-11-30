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

CI (`.github/workflows/ci.yml`) runs the same on Linux with `talosctl` v1.14.0,
v1.14.2 and v1.14.7. A new `talosctl` version there needs the SHA-256 of its
`talosctl-linux-amd64` from the release page.

 A new inventory key, flag or message needs
its line in `docs/` in the same change; tests check that.
