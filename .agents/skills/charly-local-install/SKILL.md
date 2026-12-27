---
name: charly-local-install
description: |-
  Install the OS packages that charly's plugins need and this host lacks, with `charly local-install`. Use when a command fails for a missing program, or `charly doctor` names packages this host lacks.
---

# charly local-install

```bash
charly doctor                              # what this host lacks; installs nothing
charly local-install --local-install       # install it, this once
charly local-install                       # install it, on a host whose local document says `local_install: true`
```

It installs the packages with `pacman`, `apt-get` or `dnf`, as root, or through `sudo` for any other user. Without a
switch it refuses: charly installs nothing on a host whose keeper has not allowed it.

| Error | What to do |
|---|---|
| `this host allows no install` | ask the host's keeper; `--local-install` allows one call |
| `<command> ended with status <n>` | the package manager refused; what it printed is above. An unknown package is often an old index: update it with the host's package manager, then try again |
| `no package manager of the system "…" is known` | install what `charly doctor` names with the host's own tool |
