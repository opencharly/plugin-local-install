# plugin-local-install

The command `charly local-install`: installs the OS packages the plugins need and this host lacks.

## What it provides

- `subcommand:local_install`, which is typed `charly local-install`: the one command of charly that installs packages on
  this host.

## Use it

```console
$ charly local-install --local-install
Summary: OS packages installed: 1
```

The option `--local-install` allows the install for this one call. Without it the command refuses, unless the host's
local document, `~/.config/charly/charly.yml`, says `local_install: true`. `charly doctor` names the packages and installs nothing.

## OpenCharly

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
