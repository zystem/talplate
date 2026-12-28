# Governance

talplate is a small project with two maintainers, of whom one is active. This file
says how it is run, so that a contributor knows what to expect, a user knows what
the controls are, and the project can go on if one of the two cannot.

## Members and roles

| Member | Role | Access to sensitive resources |
|---|---|---|
| `zystem` (the owner of the repository) | maintainer: decides, reviews and merges, makes releases, answers security reports, holds the settings of the repository (rulesets, security settings, Dependabot) and the badge entry | admin of the repository, its settings and its CI |
| `Juliesergienko` | second maintainer: reviews and merges pull requests, triages and closes issues, makes releases (a tag starts the release workflow) | write access to the repository (the most that a collaborator of a personal repository can have) |
| contributors | anyone who sends a pull request or an issue | none |

This is the complete list of members with access to sensitive resources; it is
changed in this file when a permission is granted or removed.

## How the project is run

- **Decisions** are made by the maintainers, in the open: in issues and pull
  requests, with the reasons in the commit message or in `docs/`. When the two
  disagree, the owner decides.
- **Contributions** come as pull requests and follow [CONTRIBUTING.md](CONTRIBUTING.md).
- **Escalated permissions** (write access, the right to publish releases, access
  to the settings) are given only to a person who has contributed accepted
  changes over time, whose identity is known to the owner, who uses two-factor
  authentication, and who has been reviewed by the owner before the permission is
  granted.
- **Releases** are made by the release workflow from a signed tag created by a
  maintainer ([CONTRIBUTING.md](CONTRIBUTING.md#releases)). The files are signed
  by the workflow itself, with no key of a person. The tag is signed with the SSH
  key of the maintainer who makes it; the keys of both maintainers are in
  [docs/allowed_signers](docs/allowed_signers) ([how to check a tag](docs/verifying-releases.md#the-tag)).
- **Review of changes**: every change to `main` is a pull request that the
  automatic checks must pass. There is one active author, so an approval by a
  second person is **not** required by the rules of the repository; the
  maintainers review each other's changes when the other has time. This is a
  decision of the owner ([docs/security-policies.md](docs/security-policies.md)).
- **Security reports** go as in [SECURITY.md](SECURITY.md).

## If one maintainer cannot go on

The project must be able to answer issues, accept changes and release a version
within a week of the loss of either maintainer. What each task needs, and who can
do it:

| Task | What it needs | Who can do it |
|---|---|---|
| create and close issues, label and answer | write access | either |
| review and merge a pull request | write access; the checks pass (the ruleset on `main`) | either |
| make a release | write access to push a tag; the steps in [CONTRIBUTING.md](CONTRIBUTING.md#releases); the workflow `release.yml` signs, attests and publishes with its own identity | either; the tag is signed with the key of whoever makes it |
| update the dependencies | Dependabot opens the pull requests; merge them | either |
| change the settings of the repository, the rulesets, the security settings, give or take access | admin | the owner only (a personal repository has no role between write and owner) |
| read private vulnerability reports | admin | the owner only; see [SECURITY.md](SECURITY.md) |

Nothing else is needed: the CI keeps no secret that a person could lose, the
project has no domain name, and the MIT license lets anyone who has a copy of the
repository carry on.

If the **owner** is the one who cannot go on, the second maintainer carries on
with write access as above. Taking over the settings and the badge entry needs the
owner's account to be handed over or the repository to be transferred (Settings →
Transfer ownership); until then the project has no way to change its settings.

If the **second maintainer** cannot go on, the owner removes the access in this
file and in the settings.

## What is not true yet

- The second maintainer has not made a release. Her signing key (fingerprint
  `SHA256:CJ6sDaGpNVxXxgfEprcfe2dzmDGtEaJmmhc2vsnVSgU`) is in
  [docs/allowed_signers](docs/allowed_signers) since 2026-12-28, but no tag was signed with it, so
  it is not checked: her first tag is checked with `git tag -v` before it is relied on.
- Almost all the code is written by one person (the criterion `bus_factor` is
  answered Unmet for this reason).
