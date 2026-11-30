# Production checklist

- Name the secrets file `*.sops.yaml`, with a `.sops.yaml` rule, and back up the
  key that decrypts it. Without the bundle you cannot add nodes.
- Existing cluster: take the bundle from it (`gensecret -from`). Never use a new one.
- Keep the inventory and patches in git. Never commit `clusterconfig/`: every file
  there holds cluster keys.
- Keep passwords (registry accounts) in `sops`-encrypted patch files.
- Where a download is not wanted (CI without GitHub, strict supply chain), set
  `talosctl` to a binary whose signature you checked yourself.
- Before the first apply to a running cluster, run every command with `-dry-run`
  and read the difference.
- Upgrade one node at a time with the commands of `talplate upgrade`, after an etcd
  snapshot; check the node and the cluster before the next one.
- `talosconfig` holds an admin key. Its certificate is renewed by `gen` in the
  last 30 days of its life.
