# Troubleshooting by message

## The inventory

| Message | Meaning | What to do |
|---|---|---|
| `the inventory is empty` | the file has no content | write it |
| `the inventory must be one YAML document` | there is a second `---` part | remove it |
| `the vars block (templates in it need quotes): ...` (`the vars block (templates in it need quotes)`), `the vars block (templates in it need quotes): line N` | `vars` is not valid YAML | quote every `{{ }}` inside `vars` |
| `vars is declared twice` | two `vars:` keys | keep one |
| `write vars as a key of its own at the start of a line` | `vars` written another way | start a line with `vars:` |
| `vars.<key>: ...` | the value of that key failed | read the rest of the line |
| `the result of a !!int value is not a whole number` | the template gave other text | fix the template |
| `the result of a !!bool value is not true or false` | the template gave other text | fix the template |
| `a template cannot have the tag ... (only !!int and !!bool)` (`(only !!int and !!bool)`) | another tag | remove it |
| `this form of value cannot hold a template` | for example an alias of a templated value | write the value out |
| `field ... not found in type` | unknown key | see the [reference](reference.md#inventory) |
| `schemaVersion must be 1` | wrong or missing | set `1` |
| `... is required` | a required key is missing | add it |
| `only letters, digits, '.', '_' and '-'` | bad `clusterName` | rename |
| `name may hold only letters, digits, '.', '_' and '-'` | bad node name | rename |
| `name is required`, `the name is used twice` | node names | give each node its own |
| `address is required` | node without address | add it |
| `must start with https://` | `endpoint` | give the full URL |
| `must look like v1.14.7` | `talosVersion` | write `vX.Y.Z` |
| `versionContract "..." must look like v1.11` | bad `versionContract` | write `vX.Y` |
| `is not supported: talplate needs v1.6 or later` (`is not supported: talplate needs v1.`) | Talos 1.5 or older | upgrade it |
| `vars must be a mapping, or a list of mappings and files` | wrong form of `vars` | see [vars](reference.md#vars) |
| `roles: unknown role "..." (controlplane or worker)` | a key of `roles` | `controlplane` or `worker` |
| `role must be controlplane or worker, not "..."` | a node's role | fix it |
| `mode must be metal, cloud or container, not "..."` | a node's mode | fix it |
| `nodes: at least one node is required` | empty `nodes` | add nodes |
| `nodes: at least one control plane is required` | only workers | add a control plane |

## Running

| Message | Meaning | What to do |
|---|---|---|
| `<secretsFile> does not exist (next to it: ...)`, then two lines of advice (`does not exist`, `existing cluster: set secretsFile to its secrets bundle`, `or take the secrets from a control plane config: talplate gensecret -from <file>`, `new cluster only: talplate gensecret`) | no secrets bundle | **existing cluster**: set `secretsFile` to the file it has, or `gensecret -from <control plane config>`; a new bundle does not fit its nodes. New cluster: `gensecret` |
| `<file> exists; talplate does not overwrite secrets` | the bundle exists | use it; remove it only if the cluster is gone |
| `<talosctl> is v1.14.0, but talosVersion is v1.14.7` (any two versions) | `talosctl` is another version | point `talosctl` to the right binary |
| `cannot read the version of` | the program is not `talosctl` | check `talosctl` |
| `<file> was not written by talplate; it is not overwritten` | with `outDir: .` a file of yours has the name of a generated one | rename your file, or use another `outDir` |
| `download of talosctl: ...`, `download of talosctl: <url> answered 404 Not Found` | no network, or there is no such release | check `talosVersion`; or set `talosctl` |
| `download of <asset>: ...` (`download of`) | the transfer broke | run again |
| `checksum of <asset> differs: got ..., sha256sum.txt has ...` (`differs: got`) | the file is not the one of the release | run again; if it stays, do not use it |
| `... has no checksum for <asset>` (`has no checksum for`) | the release has no file for this system | set `talosctl` |
| `no node ... in the inventory` | `apply` with an unknown name | check the name |
| `...; run "talplate gen" first` | no config file yet | run `gen` |
| `vars: ...` | a file of `vars` cannot be read or decrypted | check the path and the `sops` key |
| `vars file ... must hold one YAML mapping` (`must hold one YAML mapping`) | the file is empty, a list, or has several documents | write `key: value` pairs |
| `node X: the installer image ... is not of talosVersion v...` (`is not of talosVersion`); the line ends with `; change the patch and run "talplate gen"` | `upgrade`: the patch still names another version | change the image, run `gen` |
| `<file> has no installer image` (`has no installer image`) | `upgrade`: the config names none | set it in a patch |
| `<file>: cannot read the config; run "talplate gen" again` (`cannot read the config; run "talplate gen" again`) | the generated file was damaged | run `gen` |
| `the configs in ... are older than the inventory, a patch, a vars file or the secrets; run "talplate gen" again` (`are older than the inventory, a patch, a vars file or the secrets; run "talplate gen" again`) | `apply`, `upgrade`: something changed since `gen` | run `gen` |
| `node X: the address A is also the address of node Y` (`is also the address of`) | two nodes, one address | fix it |
| `kubernetesVersion "..." must look like v1.37.1` | not `vX.Y.Z` | fix it |
| `versionContract vX is newer than talosVersion vY` (`is newer than talosVersion`) | a format `talosctl` does not know | lower it |
| `<redacted>` in a message | a value was hidden | read the file named in the message |
| `warning: <file> is not encrypted and holds all keys of the cluster; ...` | the secrets bundle is in clear text (from `gensecret` and from every `gen`) | encrypt it with the `sops` command that follows; talplate reads it under the same name |
| `<file> is not the talosctl of release vX (SHA-256 ..., expected ...); it was not run: remove it, or set talosctl in the inventory` (`); it was not run: remove it, or set talosctl in the inventory`) | the file next to the inventory was changed or is another program | find out why; then remove it |
| `cannot check <file>: ...; to use it anyway set talosctl in the inventory` (`; to use it anyway set talosctl in the inventory`) | unknown file and the release cannot be asked | get the network back, or name the file with `talosctl:` if you trust it |
| `nothing was written` | one or more nodes failed; the lines below say which | fix them, run again |
| `the rendered patch is not valid YAML` | the template made bad YAML | check indentation and quoting |
| `the rendered patch is not a mapping (JSON patches are not supported)` | a list at the top | write a strategic merge patch |
| `base config` | the output of `talosctl gen config` could not be read | report it, with the version |
| `map has no entry for key` | a template name does not exist | see [templates](reference.md#templates) |

## From talosctl

| Message | What to do |
|---|---|
| `'auto' and 'hostname' cannot be set at the same time` | add `auto: "off"` next to `hostname` |
| `static hostname is already set in v1alpha1 config` | use `HostnameConfig`, not `machine.network.hostname` |
| `is already set in v1alpha1 config`, `incompatible with v1alpha1 config` | an old field: see [migrate](migrate.md) |
| `unknown keys found during decoding` | a field that this `talosctl` does not know |
| `only allowed on control plane machines` | move the patch to `roles.controlplane.patches` |
