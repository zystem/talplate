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
`fuzz-pr-go.yml` of `zystem/ci` (v0.1.5) runs `tools/fuzz.py` for 300 seconds, divided
among the targets. It is a required check of the ruleset for `main`. A crash fails the
job and the input is uploaded.

The long run is on CiNim, every week (Saturday), through the same `tools/fuzz.py`: 10800
seconds, about 1350 seconds for each target, with the corpus kept between runs as a cache.
The next run starts from the newest corpus. This repository has no weekly job on GitHub
(removed on 2026-12-27; the weekly runs on Buildbot were removed on 2026-12-24, and Buildbot itself
was taken out of the cluster on 2026-12-27, reported by its session). The
reason: a GitHub job started from the seeds each time and kept no corpus, so 45 minutes
for each target never added up. The trigger (the seconds) is set in CiNim, not here.

## One entry point: `tools/fuzz.py`

Every runner (a CI job, CiNim) calls the same program (Buildbot did too, until it was removed):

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
5,610,732 and 192 corpus files.

On 2026-12-26 the weekly run passed on CiNim (run `s1_1k3gd1xtcya`, `main`, 10800
seconds requested, 18:34 to 21:35 UTC; reported by its session, JUnit read with an XML
parser): 8 targets, 0 failures, 0 crashes, 10 807 seconds measured, about 100.3 million
executions, each target 1350 to 1351 seconds of 1350. Executions and corpus files for each
target:

| Target | Executions | Corpus files |
|---|---|---|
| `FuzzBaseDocs` | 15 644 996 | 1017 |
| `FuzzFindSum` | 17 257 601 | 98 |
| `FuzzHasContent` | 13 996 125 | 990 |
| `FuzzLoadInventory` | 2 310 252 | 1121 |
| `FuzzMaskDecoding` | 19 671 425 | 213 |
| `FuzzRedact` | 17 898 692 | 270 |
| `FuzzRender` | 10 838 716 | 608 |
| `FuzzSameTalosconfig` | 1 920 649 | 1142 |

The run restored 3295 files, the corpus imported from Buildbot (a copy of that corpus is kept in the
storage of the owner, `corpus-backup/2026-12-23/fuzzall-talplate.tar`, SHA-256 checked by its session), and saved 5459 files
(262 117 bytes). **Not run**: a second weekly run, so the growth of the corpus from week
to week is not seen yet; a run of more than 10800 seconds.

## What is not covered

- **Sprig functions with a size.** `FuzzRender` skips texts that contain `until`,
  `repeat`, key or certificate functions: they take time or memory in proportion
  to a number, and the fuzzer would only find that again and again.
- **`env`, `expandenv`, the clock and random values** are not defined in
  templates (checked by `TestRenderIsHermetic`), so they need no target.
- The calls of `talosctl` and `sops` themselves are not fuzzed; they are other
  programs.
