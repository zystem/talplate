# Upgrade talplate

Replace the binary with the one of the new release and check it
([verify](verifying-releases.md)). Then run `talplate gen`: `apply` and `upgrade`
refuse configs whose inputs changed, and print what to do.

Read [CHANGELOG.md](../CHANGELOG.md) for every release between yours and the new
one. Before 1.0 a minor version may change the inventory or the output; the
changelog says so and how to move.

| From | To | To do |
|---|---|---|
| 0.3.3 | 0.3.4 | nothing; the program is the same. The release also has a deb, an rpm and an AppImage ([verify](verifying-releases.md#packages)) |
| 0.3.2 | 0.3.3 | nothing; an error message that quotes two overlapping secrets now hides both completely |
| 0.3.1 | 0.3.2 | nothing in the program except that `talplate version` prints the commit; the files of the release are verified differently ([verify](verifying-releases.md#releases-built-by-release-go)) |
| 0.3.0 | 0.3.1 | nothing; the program is the same, the tag is signed ([verify](verifying-releases.md#the-tag)) |
| 0.2.1 | 0.3.0 | patch templates are hermetic: a template that uses `env`, `expandenv`, `getHostByName`, `now`, `date` or a `rand*` function or `uuidv4` now fails with "not defined"; put such a value in `vars` ([migrate](migrate.md)) |
| 0.2.0 | 0.2.1 | nothing; a `talosctl` next to an inventory is checked against its release at its first use, which needs the network once |
| 0.1.0 | 0.2.0 | nothing |

Only the latest release is supported: [SECURITY.md](../SECURITY.md).
