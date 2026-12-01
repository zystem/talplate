# Roadmap

## Intends to do

- Commands for a new cluster: print `bootstrap` and `kubeconfig`, with a how-to
  from empty nodes to `kubectl`.
- Print `talosctl upgrade-k8s`.
- A `diff` of all nodes (`apply-config --dry-run`) in one output without secrets.

## Considers (no date)

- Import of a talhelper `talconfig.yaml`.
- A second maintainer.
- Tests on macOS.

## Does not intend to do

- Use the Talos Go libraries, or know the schema of the machine config.
- Change nodes by itself: it writes files and prints commands.
- Cryptography of its own.
