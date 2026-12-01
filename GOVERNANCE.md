# Governance

talplate is a small project run by one maintainer.

## Members and roles

| Member | Role | Access to sensitive resources |
|---|---|---|
| `zystem` (the owner of the repository) | maintainer: decides, reviews and merges, makes releases, answers security reports, holds the settings of the repository | admin of the repository, its settings and its CI |
| contributors | anyone who sends a pull request or an issue | none |

This is the complete list of members with access to sensitive resources; it is
changed in this file when a permission is granted or removed.

## How the project is run

- **Decisions** are made by the maintainer, in the open: in issues and pull
  requests, with the reasons in the commit message or in `docs/`.
- **Contributions** come as pull requests and follow [CONTRIBUTING.md](CONTRIBUTING.md).
- **Escalated permissions** (write access, the right to publish releases, access
  to the settings) are given only to a person who has contributed accepted
  changes over time, whose identity is known to the owner, who uses two-factor
  authentication, and who has been reviewed by the owner before the permission is
  granted.
- **Releases** are made by the release workflow from a tag. No person holds a
  signing key of the project: the signature is keyless, bound to the workflow.
- **Review**: there is one active author, so a change is not approved by a second
  person. It must pass the automatic checks.
- **Security reports** go as in [SECURITY.md](SECURITY.md).

## If the maintainer cannot go on

There is no second person with access today, so the project cannot promise to go
on without a break. The CI keeps no secret that could be lost, and the MIT
license lets anyone who has a copy of the repository carry on.
