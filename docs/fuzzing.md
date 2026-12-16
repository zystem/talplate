# Fuzzing

How-to: run the fuzz targets, and what they do not cover.

## What is fuzzed

Native Go fuzzing, `internal/talplate/fuzz_test.go`. Each target reads input that
talplate does not control and checks an invariant, not only that nothing crashes.

| Target | Input | Invariant |
|---|---|---|
| `FuzzLoadInventory` | an inventory file with its `vars` and templates | no panic; a result is an inventory or an error. `PATH` is empty: nothing may start `sops` or `talosctl` |
| `FuzzRender` | a patch template | a text without `{{` comes out unchanged |
| `FuzzBaseDocs` | the base config from `talosctl gen config` | each document is stored under its own `kind` |
| `FuzzHasContent` | a rendered patch | an empty document at the end does not change the answer |
| `FuzzFindSum` | a `sha256sum.txt` of a release | a result is 64 characters and is in the text |
| `FuzzSameTalosconfig` | a `talosconfig` and a new one | a file without a certificate is never "the same" |
| `FuzzRedact` | a secret and an error message | the secret is not in the message |
| `FuzzMaskDecoding` | the stderr of `talosctl` | a text without the marker is not changed |

## Run

    go test -run 'Fuzz' ./internal/talplate                     # the seeds and the saved crashes
    make fuzz TARGET=FuzzRender FUZZTIME=60s                    # one target, JUnit in build/fuzz-FuzzRender.xml

    build/fuzz-FuzzRender.xml: 1 tests, 0 failures, 0 errors, 0 skipped

A crash is written to `internal/talplate/testdata/fuzz/<target>/`. Commit that file:
it is a test from then on. A crash is a fault to mend in the code, not a reason to
skip the target or shorten its time.

## In CI

`.github/workflows/fuzz.yml`: on every pull request each target runs 60 seconds;
every week (Sunday 03:52 UTC) each runs 45 minutes. The JUnit files and any crash
are kept as workflow artifacts.

## What is not covered

- **Sprig functions with a size.** `FuzzRender` skips texts that contain `until`,
  `repeat`, `rand`, key or certificate functions: they take time or memory in
  proportion to a number, and the fuzzer would only find that again and again.
- **`env` and `expandenv`.** A patch template can read the environment of the
  process (checked on 2026-12-16 with `{{ env "NAME" }}`). Patch files are as
  trusted as the code of the repository; a pull request that changes them runs
  with the environment of its job.
- The calls of `talosctl` and `sops` themselves are not fuzzed; they are other
  programs.
