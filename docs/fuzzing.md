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

`.github/workflows/fuzz.yml`: on every pull request the shared workflow
`fuzz-pr-go.yml` of `zystem/ci` (v0.1.2) runs `tools/fuzz.py` for 300 seconds, divided
among the targets; every week (Sunday 03:52 UTC) each target runs 45 minutes with
`make fuzz`. The weekly run goes when a weekly run of hours through `tools/fuzz.py` has
passed on CiNim. Until then it is the only weekly run: the weekly runs on Buildbot were
removed on 2026-12-24. The JUnit files and any crash are kept as workflow artifacts. The run on pull requests is a required check of
the ruleset for `main`.

## One entry point: `tools/fuzz.py`

Every runner (a CI job, CiNim, Buildbot) calls the same program:

    python3 -I tools/fuzz.py --seconds N --corpus DIR --crashes DIR --cache DIR --junit FILE

It finds each `FuzzXxx` target, builds the test binaries, replays the seeds and
`testdata/fuzz`, and fuzzes each target for `N` divided by the number of targets.
`DIR/<target>/` is the corpus that stays between runs (seeded from `testdata/fuzz`
when empty); a failing input goes to `--crashes DIR/<target>/` and is taken out of
the work tree. `--cache DIR` is a folder that may be wiped at any time: the Go build
cache and the module cache (with a toolchain download) go there and nowhere else, and
the modules are fetched before the fuzzing starts. Without the flag the caches of the
environment are used. The JUnit file has one case for each target, with the properties
`seconds_requested`, `seconds_measured`, `execs` and `corpus_files`. The exit code is
0 only when no target failed and each one measured at least 90 % of its seconds.

Run on 2026-12-20 with `--cache` pointing at an empty folder (24 seconds, 3 for each target): all 8 targets ran, exit code 0, the corpus folder held only the 8 target folders, the cache folder 485 MB. Before that, on a laptop with 48 seconds (6 for each of the 8 targets): all 8 ran,
exit code 0, 7 to 92 corpus files for each target. A deliberate crash in a copy of the
repository gave `FAIL`, exit code 1 and the input in the crashes folder. On 2026-12-24
CiNim ran it on `main` (run `s1_1k3chgpzw44`, 180 seconds, Go 1.26.12; reported by its
session, JUnit read with an XML parser): 8 targets, 0 crashes, each target
measured 22 to 23 seconds of the 22 requested. Buildbot ran it on `main` for one hour
(build 2 of `fuzz-talplate`, started 2026-12-23/24, `--cache` on; reported by its session):
8 targets of 450 seconds each, 3606 of 3600 seconds measured, 0 crashes, from 779,303
executions (`FuzzSameTalosconfig`) to 6,779,162 (`FuzzMaskDecoding`); `FuzzRedact` had
5,610,732 and 192 corpus files. **Not run**: a weekly run of hours on CiNim (it has no
trigger yet), and a run of 10800 seconds anywhere; the corpus of the Buildbot run is not
copied to CiNim. The weekly run above stays until a run of hours has passed on CiNim.

## What is not covered

- **Sprig functions with a size.** `FuzzRender` skips texts that contain `until`,
  `repeat`, key or certificate functions: they take time or memory in proportion
  to a number, and the fuzzer would only find that again and again.
- **`env`, `expandenv`, the clock and random values** are not defined in
  templates (checked by `TestRenderIsHermetic`), so they need no target.
- The calls of `talosctl` and `sops` themselves are not fuzzed; they are other
  programs.
