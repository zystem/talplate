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

Tools: `go vet`, `staticcheck` (all checks), CodeQL, on every push and pull
request. A finding of `go vet` or `staticcheck` fails the build and is fixed
before the merge. A CodeQL finding of high severity or above is fixed before the
merge, others before the next release. Checks are not switched off to pass.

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
