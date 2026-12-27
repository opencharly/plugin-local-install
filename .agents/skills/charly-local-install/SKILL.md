---
name: charly-local-install
description: |-
  Install the OS packages that charly's plugins need and this host lacks, with `charly local-install`. Use when `charly doctor` names packages this host lacks, or a charly command fails for a program that one of them brings.
---

# charly local-install

```bash
charly doctor                              # what this host lacks; installs nothing
charly local-install --local-install       # install it, in this call only
charly local-install                       # install it, on a host that allows installs
```

It installs what `charly doctor` names, and nothing else: a program no plugin asks for is yours to install. It takes no
package names and does not ask again before it installs.

**Who allows it.** The person who runs the host decides whether charly may install on it. For one call that is the
option `--local-install`. For every call it is this line at the top level of the host's local document,
`~/.config/charly/charly.yml`:

```yaml
local_install: true
```

With neither, the command refuses and changes nothing.

**How it installs.** It runs `pacman`, `apt-get` or `dnf`, as root, or through `sudo` for any other user; `sudo` may ask
for a password. When nothing is missing it runs none of them and ends with 0.

| Error | What to do |
|---|---|
| `this host allows no install` | ask who runs the host, then use one of the two ways above |
| `<command> ended with status <n>` | `sudo` or the package manager refused, and printed why above. A package it does not find is often an old index: run `apt-get update`, `dnf makecache` or `pacman -Syu` as root, then try again. `pacman -Syu` upgrades the whole host too, as Arch asks for |
| `database file for '…' does not exist` | this host has never fetched the index of `pacman`: run `pacman -Syu` as root, then try again |
| `no package manager of the system "…" is known` | install what `charly doctor` names with the host's own tool |
