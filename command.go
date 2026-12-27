package localinstall

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/opencharly/plugin-local-install/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/ospackage"
	"github.com/opencharly/spec/callerror"
	"github.com/opencharly/spec/hostenv"
	"github.com/opencharly/spec/spec"
)

func run(ctx context.Context, c sdk.Command, a params.LocalInstallArgument) error {
	core, ok := sdk.ExecutorFromContext(ctx)
	if !ok {
		var err error
		if core, err = sdk.ExecutorFromHost(""); err != nil {
			return callerror.Errorf("unavailable", "%s", err)
		}
	}
	if !a.Local_install {
		if err := enabled(ctx, core); err != nil {
			return err
		}
	}
	missing, err := lacking(ctx, core)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		if err := install(ctx, c, missing); err != nil {
			return err
		}
	}
	if c.Format == "json" {
		return json.NewEncoder(c.Stdout).Encode(struct {
			Installed []spec.OsPackage `json:"installed"`
		}{append([]spec.OsPackage{}, missing...)})
	}
	_, err = fmt.Fprintf(c.Stdout, "Summary: OS packages installed: %d\n", len(missing))
	return err
}

// enabled is an error while the local document does not switch `local_install` on.
func enabled(ctx context.Context, core *sdk.Executor) error {
	value, err := core.Get(ctx, spec.StoreKeyWire{LocalDocument: &struct{}{}})
	if err != nil {
		return err
	}
	if value.LocalDocument == nil {
		return callerror.Errorf("internal", "core answered with no `local_document`")
	}
	content, err := base64.StdEncoding.DecodeString(string(value.LocalDocument.Content))
	if err != nil {
		return callerror.Errorf("internal", "the local document: %s", err)
	}
	var document struct {
		LocalInstall bool `yaml:"local_install"`
	}
	if err := yaml.Unmarshal(content, &document); err != nil {
		return callerror.Errorf("invalid", "the local document: %s", err)
	}
	if !document.LocalInstall {
		return callerror.Errorf("denied", "this host allows no install: its local document does not say `local_install: true`; --local-install allows this one, and `charly doctor` names the packages")
	}
	return nil
}

// lacking are the packages the plugins need and this host does not have, each one once.
func lacking(ctx context.Context, core *sdk.Executor) ([]spec.OsPackage, error) {
	value, err := core.Get(ctx, spec.StoreKeyWire{PluginPackage: &struct{}{}})
	if err != nil {
		return nil, err
	}
	if value.PluginPackage == nil {
		return nil, callerror.Errorf("internal", "core answered with no `plugin_package`")
	}
	var needed []spec.OsPackage
	for _, plugin := range *value.PluginPackage {
		needed = append(needed, plugin.Package...)
	}
	slices.Sort(needed)
	missing, err := ospackage.Missing(ctx, slices.Compact(needed))
	if err != nil {
		return nil, callerror.Errorf("unavailable", "%s", err)
	}
	return missing, nil
}

// installers are the commands that install packages, by the package format of the host.
var installers = map[string][]string{
	"pac": {"/usr/bin/pacman", "-S", "--needed", "--noconfirm", "--"},
	"deb": {"/usr/bin/env", "DEBIAN_FRONTEND=noninteractive", "/usr/bin/apt-get", "install", "-y", "--"},
	"rpm": {"/usr/bin/dnf", "install", "-y", "--"},
}

// install runs the package manager as root, through sudo for any other user. It fails for a package it does not know.
func install(ctx context.Context, c sdk.Command, names []spec.OsPackage) error {
	host, err := hostenv.DetectHostDistro()
	if err != nil {
		return callerror.Errorf("unavailable", "%s", err)
	}
	argv := slices.Clone(installers[host.FormatHint()])
	if len(argv) == 0 {
		return callerror.Errorf("unavailable", "no package manager of the system %q is known", host.ID)
	}
	if os.Geteuid() != 0 {
		argv = append([]string{"/usr/bin/sudo", "--"}, argv...)
	}
	for _, name := range names {
		argv = append(argv, string(name))
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Env = []string{"LC_ALL=C", "PATH=/usr/sbin:/usr/bin:/sbin:/bin"} // a maintainer script needs one
	cmd.Stdout, cmd.Stderr = progress(c), c.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			return callerror.Errorf("unavailable", "%s ended with status %d", strings.Join(argv, " "), exit.ExitCode())
		}
		return callerror.Errorf("unavailable", "%s", err)
	}
	return nil
}

// progress is where the package manager writes: beside the report, when that is for a program (D-CLI-4).
func progress(c sdk.Command) io.Writer {
	if c.Format == "json" {
		return c.Stderr
	}
	return c.Stdout
}
