# FAQ

**Does it change my nodes?** No. `apply` and `upgrade` only print commands.

**Does a new Talos release need a new talplate?** No, unless `talosctl` changes the
commands talplate calls.

**Which Talos releases?** 1.6 and later: see [releases](reference.md#releases).

**Is the node name the hostname?** Only if a patch sets `HostnameConfig` from
`.Node.Name`, as the demo does.

**Why is nothing written when one node fails?** So that the directory never mixes
old and new configs because of an error in a patch.
