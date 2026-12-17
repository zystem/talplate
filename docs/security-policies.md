# Security policies

The rules the project holds itself to; the automatic parts are in `.github/`.

## Dependencies

Chosen only when the standard library cannot do it and the module is widely used.
Obtained with Go modules, pinned in `go.mod` and checked by `go.sum` and the Go
checksum database. Tracked by Dependabot (weekly) and listed in the SBOM of each
release. Licenses must be permissive (MIT, BSD, Apache-2.0, ISC, MPL-2.0).

## Findings in dependencies (software composition analysis)

Tools: `govulncheck` on every push and pull request and every day
(`.github/workflows/govulncheck.yml`), Dependabot. OpenSSF Scorecard runs on
every push to `main` and every week (`.github/workflows/scorecard.yml`); its
result goes to code scanning.

| Severity | A fix exists | No fix exists |
|---|---|---|
| critical, high | before the next release, at once if the code is reached | recorded with why it is not exploitable |
| medium | within 30 days | recorded |
| low | at the next routine update | none |

Before a release the CI of the tagged commit must be green, which includes
`govulncheck`; no release is made with a known critical or high finding that is
reached. A malicious or typo-squatting dependency is not accepted: every new
module is looked at in the pull request that adds it.

## Vulnerabilities that do not affect talplate (VEX)

Each release carries `talplate.openvex.json`, made by `govulncheck`: its
statements say which known vulnerabilities in modules do not affect talplate. A
file without statements means that none was found when it was built.

## Findings of static analysis (SAST)

Tools: `go vet`, `staticcheck` (all checks), `golangci-lint`, CodeQL, on every
push and pull request. `golangci-lint` (v2.16.0, `make golangci`) runs the
linters listed in `.golangci.yml`: `errcheck`, `govet`, `ineffassign`,
`staticcheck`, `unused`, `gocyclo` (at most 30), `misspell`, `gosec` and the
formatter `gofmt`. A finding of `go vet`, `staticcheck` or `golangci-lint` fails
the build and is fixed before the merge. A `//nolint` needs its reason written
next to it; the first run (2026-12-17) had 89 findings, which were mended in the
code (two functions split, modes of test files tightened, errors of `Close` and
of writes to the terminal handled) or marked with a reason (`gosec` G204 and G304
for the files and programs the user names). A CodeQL finding of high severity or
above is fixed before the merge, others before the next release. Checks are not
switched off to pass.

## OpenSSF Scorecard: checks below 10 that are accepted

Scorecard runs on every push to `main` and every week
(`.github/workflows/scorecard.yml`). Read on 2026-12-16 (score 7.2, Scorecard
v5.7.0). A check below 10 is mended, or written here with its reason; the score is
never raised by a trick.

| Check | Score | Decision |
|---|---|---|
| Code-Review | 0 | Accepted. One active author and no required approval (the decision on `OSPS-QA-07.01`): the checks must pass, the maintainers review each other by convention. |
| Branch-Protection | 3 | Accepted. The ruleset on `main` forbids force push and deletion, requires a pull request and the status checks, and has no bypass: that is Tier 1. Scorecard gives the next points only for a required approver (Tier 2), which is not turned on for the same reason as Code-Review. |
| Contributors | 0 | Accepted. One author; it changes only with contributors from other organizations. |
| Maintained | 0 | Time. The project is younger than 90 days. |
| SAST | 8 | Time. CodeQL runs on every pull request and on `main`; 8 of the 17 commits in the window are older than CodeQL (before 2026-12-01) and history is not rewritten. The score rises as the window moves on. |
| Signed-Releases | 8 | Rises with the next release, which is the first to carry `<binary>.intoto.jsonl` (see [verify a release](verifying-releases.md)). Not run on a real release yet. |
| CII-Best-Practices | 0 | Open: the project is not yet entered at bestpractices.dev. |
| Packaging | not scored | Scorecard finds no packaging workflow; the program is released as signed binaries on GitHub. |

## Secrets and credentials

- No secret of a cluster is in the repository; tests make throwaway ones. GitHub
  secret scanning with push protection is on.
- The CI keeps no long-lived secret: the release uses the token of the run and
  the identity of the workflow for signing.
- A secret that leaked is treated as compromised and replaced first.
- What the program does with the secrets of a user: [SECURITY.md](../SECURITY.md).

## Security assessment

The [threat model](threat-model.md) and [assurance case](assurance-case.md) of
2026-12-01 are the current assessment, made by the maintainer, not by an outside
auditor. It is repeated for a change that adds a trust boundary.
