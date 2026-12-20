# Security

## Report a vulnerability

Use **Report a vulnerability** on the
[Security tab](https://github.com/zystem/talplate/security) of the repository.
Do not put details of an unfixed problem into a public issue. Never attach real
secrets, inventories or machine configs; a reproduction with a new `gensecret`
bundle is enough. Say what you saw, with which version, and how to see it again.

## Coordinated disclosure, and the timeframe

- **Acknowledgement** within 7 days of a report; an assessment (confirmed, not
  reproducible, not a vulnerability) within 14 days.
- **Fix**: a confirmed problem is fixed and tested first; for high and critical
  severity the target is a release within 30 days, for the rest the next release.
  The reporter is told when the fix is ready.
- **Disclosure**: after the fix is released, or after 90 days if no fix is
  possible, whichever is first. It is then described in the changelog and in a
  GitHub security advisory, with the reporter named if they wish. That is where
  the data about vulnerabilities found is public.
- This is a project with one active maintainer: when the owner is away, answers take
  longer (only the owner can read private reports). If there is no answer in 14 days,
  open a public issue **without details** that asks for a security contact.

## What is supported

- **Scope**: the latest release and the head of `main`. Earlier releases get no
  fix: update to the latest.
- **Duration**: a release is supported until the next one is made.
- **End of support**: the release notes of its successor replace it.
- Verify a release: [docs/verifying-releases.md](docs/verifying-releases.md).
  Policies: [docs/security-policies.md](docs/security-policies.md).

## What talplate trusts

- **The inventory and the templates are code.** `talosctl:` names a program that
  is run, and templates can read your environment (`env`). Do not run `gen` on a
  directory you have not read.
- A `talosctl` named by `talosctl:` or found in `PATH` is run as it is.
- A `talosctl` that talplate downloads, or finds next to the inventory, must have
  the SHA-256 of its release before it is run. The checksum comes from the same
  GitHub release; signatures of Talos releases are not checked.
- `sops` is taken from `PATH`.

## What talplate protects, and how far

- Decrypted secrets are written to a temporary directory (mode 0700) and removed
  when the run ends, also after SIGINT, SIGTERM, SIGHUP and SIGQUIT. **After
  SIGKILL or a power cut they stay** in the temporary directory.
- Generated files have mode 0600 and are listed in `.gitignore` before they are
  written. They hold the keys of the cluster in clear text.
- Error messages hide known secrets. This lowers the risk and does not remove it:
  see [the reference](docs/reference.md#secrets-in-messages).
- A secrets bundle in clear text is only warned about.

## More

[Threat model](docs/threat-model.md), [assurance case](docs/assurance-case.md).
