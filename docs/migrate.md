# Move an existing cluster, or move patches to 1.14

## Keep the old format

A cluster that was created with an older Talos and then upgraded still has the
single-document config. Do not rewrite its patches: set `versionContract` to the
version the cluster was created with, and use the old patches as they are. Then
compare the generated files with the configs on the nodes:

    talosctl -n <address> get machineconfig v1alpha1 -o jsonpath='{.spec}'

Done on 2026-11-30 for one cluster (created with 1.11, running 1.14.2): its old
patches validate with `versionContract: v1.11.6`.

## Move patches to the 1.14 documents

For patches written for 1.13 or older (by hand or for talhelper). Replace each
field on the left by the documents on the right. A full set that validates is in
[examples/demo](../examples/demo).

| v1alpha1 | 1.14 |
|---|---|
| `machine.install` | `UnattendedInstallConfig` |
| `machine.network.hostname` | `HostnameConfig` |
| `machine.network.nameservers` | `ResolverConfig` |
| `machine.network.interfaces` (selector by MAC, address, route, VIP) | `LinkAliasConfig`, `LinkConfig`, `Layer2VIPConfig` |
| `machine.nodeLabels` | `KubeNodeConfig.labels` |
| `cluster.network` subnets | `KubeNetworkConfig` |
| `cluster.network.cni: custom` | delete `KubeFlannelCNIConfig`, add `KubeExternalManifestConfig` |
| `cluster.apiServer.admissionControl` | `KubeAdmissionControlConfig` |
| `machine.sysctls` (still accepted) | `SysctlConfig.params` |
| `machine.kernel.modules` (still accepted) | `KernelModuleConfig`, one per module |
| `machine.registries` (still accepted) | `RegistryMirrorConfig`, `RegistryAuthConfig` |
| `machine.kubelet.extraMounts` | no field in `KubeletConfig`; see the next section |
| `machine.seccompProfiles`, `cluster.etcd` | unchanged |

`talosctl` releases differ in what they fill in: v1.14.2 refuses an
`UnattendedInstallConfig` without `provisioning.diskSelector.match`, v1.14.7 adds
the disk itself. Write the whole document in the patch.

## kubelet extraMounts

Delete the `KubeletConfig` document and give the whole
`machine.kubelet` section (image included) in a second patch. This passes
`validate`; **not run on a node**. The documented way for host paths is
`UserVolumeConfig` under `/var/mnt/<name>`, which means moving the data path.

Checked on 2026-11-30 with `talosctl` v1.14.7 (`validate --strict`), not on a node.

## From talhelper

- `talconfig.yaml` is not read: write `talplate.yaml` ([reference](reference.md#inventory)).
- The `talsecret.yaml` of talhelper as `secretsFile`: **not tried**. If `talosctl`
  refuses it, make a bundle from a running control plane config with `gensecret -from`.
- `${name}` in `talconfig.yaml` becomes `{{ .Vars.name }}` in `talplate.yaml`.
- `talenv.yaml` becomes a file in `vars`, and `${name}` becomes `{{ .Vars.name }}`.
- In templates only `.MachineConfig.MachineType` and `.ClusterConfig.ClusterName` remain.
- Templates are hermetic: `env`, `expandenv`, `getHostByName`, `now`, `date` and the other
  date functions, `randAlphaNum` and the other random ones, and `uuidv4` are not defined.
  Put such a value in `vars` ([reference](reference.md#templates)).
- Global patches no longer override node patches.
