#!/usr/bin/env python3
"""The one entry point for the fuzzing of talplate.

    python3 -I tools/fuzz.py --seconds N --corpus DIR --crashes DIR --cache DIR --junit FILE

It finds every FuzzXxx target of the repository, builds the test binaries with
fuzzing instrumentation, replays the seeds and the regression corpus
(testdata/fuzz), then fuzzes each target for its share of N seconds.

  --corpus DIR   a folder that outlives the run: DIR/<target>/ for each target.
                 An empty folder is seeded from testdata/fuzz/<target>/. The Go
                 fuzzer keeps the corpus small by itself (it keeps only inputs
                 that add coverage), so no separate merge step runs.
  --crashes DIR  every failing input is written to DIR/<target>/ and taken out of
                 the work tree, so nothing is left behind in the repository.
  --cache DIR    a folder that outlives the run but may be wiped at any time: the
                 Go build cache (GOCACHE) and the module cache (GOMODCACHE, which
                 also takes a toolchain download) go there and nowhere else. The
                 modules are fetched before the fuzzing, never during it. Without
                 the flag the caches of the environment are used.
  --junit FILE   one test case for each target, with the properties
                 seconds_requested, seconds_measured, execs and corpus_files.

Exit code 0 only when no target failed and each one measured at least 90 % of its
seconds. The script uses the standard library only and needs no network and no
token; the build needs the Go modules in the module cache. A shell is never used.
"""

import argparse
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MIN_SHARE = 0.9
TARGET_RE = re.compile(r"^func (Fuzz\w+)\(\w+ \*testing\.F\)", re.MULTILINE)
EXECS_RE = re.compile(r"execs: (\d+)")


def find_targets():
    """Map each fuzz target to the directory of its package."""
    found = {}
    for path in sorted(ROOT.rglob("*_test.go")):
        parts = path.relative_to(ROOT).parts
        if "vendor" in parts or any(p.startswith(".") for p in parts):
            continue
        for name in TARGET_RE.findall(path.read_text(encoding="utf-8")):
            if name in found and found[name] != path.parent:
                sys.exit(f"fuzz.py: target {name} is defined in two packages")
            found[name] = path.parent
    return found


def files_in(path):
    return sorted(p for p in path.glob("*") if p.is_file()) if path.is_dir() else []


def run(args, cwd, timeout, env=None):
    """Run one program with an argument list; return (code, output)."""
    proc = subprocess.run(
        args,
        cwd=cwd,
        env=env,
        stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        errors="replace",
        timeout=timeout,
        check=False,
    )
    return proc.returncode, proc.stdout


def build(pkgdirs, workdir, env):
    """Fetch the modules, then build one instrumented test binary for each package."""
    code, text = run(["go", "mod", "download"], ROOT, 1800, env)
    if code != 0:
        sys.exit(f"fuzz.py: go mod download failed:\n{text}")
    bins = {}
    for i, pkg in enumerate(sorted(set(pkgdirs.values()))):
        out = workdir / f"pkg{i}.test"
        rel = "./" + pkg.relative_to(ROOT).as_posix()
        code, text = run(["go", "test", "-c", "-fuzz", ".", "-o", str(out), rel], ROOT, 1800, env)
        if code != 0:
            sys.exit(f"fuzz.py: the build of {rel} failed:\n{text}")
        bins[pkg] = out
    return bins


def fuzz_target(name, pkg, binary, seconds, corpus, crashes, env):
    """Replay, then fuzz one target. Return a dict with the result."""
    res = {"name": name, "requested": seconds, "measured": 0.0, "execs": 0,
           "corpus_files": 0, "failure": None, "error": None}
    seeds = pkg / "testdata" / "fuzz" / name
    before = {p.name for p in files_in(seeds)}
    tdir = corpus / name
    tdir.mkdir(parents=True, exist_ok=True)
    if not files_in(tdir):
        for p in files_in(seeds):
            shutil.copy2(p, tdir / p.name)

    def collect_crash():
        """Move the inputs written by this run out of the work tree."""
        new = [p for p in files_in(seeds) if p.name not in before]
        for p in new:
            dest = crashes / name
            dest.mkdir(parents=True, exist_ok=True)
            shutil.move(str(p), str(dest / p.name))
        if not before and seeds.is_dir() and not files_in(seeds):
            seeds.rmdir()  # the folder was made by this run
        return new

    # The seeds and the regression corpus are replayed first.
    code, text = run([str(binary), f"-test.run=^{name}$", "-test.timeout=600s"], pkg, 900, env)
    if code != 0:
        collect_crash()
        res["failure"] = "replay of the seeds and the saved inputs failed:\n" + text[-3000:]
        return res

    start = time.monotonic()
    try:
        code, text = run(
            [str(binary), "-test.run=^$", f"-test.fuzz=^{name}$", f"-test.fuzztime={seconds}s",
             f"-test.fuzzcachedir={corpus}", f"-test.timeout={seconds + 900}s"],
            pkg, seconds + 1200, env)
    except subprocess.TimeoutExpired:
        res["error"] = "the fuzz process did not stop in time"
        res["measured"] = time.monotonic() - start
        return res
    res["measured"] = time.monotonic() - start
    execs = EXECS_RE.findall(text)
    res["execs"] = int(execs[-1]) if execs else 0
    res["corpus_files"] = len(files_in(tdir))
    if code != 0:
        if collect_crash():
            res["failure"] = "a crash:\n" + text[-3000:]
        else:
            res["error"] = f"the fuzz process exited with {code} and left no input:\n" + text[-3000:]
    elif res["measured"] < MIN_SHARE * seconds:
        res["error"] = f"measured {res['measured']:.1f} s of {seconds} s (under {MIN_SHARE:.0%})"
    return res


def write_junit(path, results):
    suite = ET.Element("testsuite", name="fuzz", tests=str(len(results)),
                       failures=str(sum(1 for r in results if r["failure"])),
                       errors=str(sum(1 for r in results if r["error"])), skipped="0")
    for r in results:
        case = ET.SubElement(suite, "testcase", classname="fuzz", name=r["name"],
                             time=f"{r['measured']:.1f}")
        props = ET.SubElement(case, "properties")
        for key, val in (("seconds_requested", r["requested"]),
                         ("seconds_measured", f"{r['measured']:.1f}"),
                         ("execs", r["execs"]), ("corpus_files", r["corpus_files"])):
            ET.SubElement(props, "property", name=key, value=str(val))
        if r["failure"]:
            ET.SubElement(case, "failure", message="a failing input").text = r["failure"]
        elif r["error"]:
            ET.SubElement(case, "error", message="the target did not run").text = r["error"]
    ET.ElementTree(suite).write(path, encoding="utf-8", xml_declaration=True)


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("--seconds", type=int, required=True, help="total seconds, shared by the targets")
    ap.add_argument("--corpus", type=Path, required=True)
    ap.add_argument("--crashes", type=Path, required=True)
    ap.add_argument("--cache", type=Path, help="a folder for the Go build and module caches")
    ap.add_argument("--junit", type=Path, required=True)
    a = ap.parse_args()

    targets = find_targets()
    if not targets:
        sys.exit("fuzz.py: no fuzz target found")
    if a.seconds < len(targets):
        sys.exit(f"fuzz.py: {a.seconds} seconds are fewer than the {len(targets)} targets")
    share = a.seconds // len(targets)
    corpus, crashes = a.corpus.resolve(), a.crashes.resolve()
    corpus.mkdir(parents=True, exist_ok=True)
    crashes.mkdir(parents=True, exist_ok=True)
    a.junit.parent.mkdir(parents=True, exist_ok=True)

    env = os.environ.copy()
    if a.cache:
        cache = a.cache.resolve()
        env["GOCACHE"] = str(cache / "go-build")
        env["GOMODCACHE"] = str(cache / "go-mod")
        (cache / "go-build").mkdir(parents=True, exist_ok=True)
        (cache / "go-mod").mkdir(parents=True, exist_ok=True)

    results = []
    try:
        with tempfile.TemporaryDirectory(prefix="fuzz-") as tmp:
            bins = build(targets, Path(tmp), env)
            for name in sorted(targets):
                pkg = targets[name]
                print(f"fuzz.py: {name}: {share} s", flush=True)
                results.append(fuzz_target(name, pkg, bins[pkg], share, corpus, crashes, env))
    finally:
        write_junit(a.junit, results)

    bad = [r for r in results if r["failure"] or r["error"]]
    for r in results:
        state = "FAIL" if r["failure"] else "ERROR" if r["error"] else "ok"
        print(f"fuzz.py: {state:5} {r['name']}: {r['measured']:.0f}/{r['requested']} s, "
              f"{r['execs']} execs, {r['corpus_files']} corpus files")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
