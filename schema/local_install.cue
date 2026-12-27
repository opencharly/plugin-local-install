package schema

import "github.com/opencharly/spec/schema"

// Install the OS packages that the plugins need and this host lacks.
//
// It installs only while the local document says `local_install: true`, or with --local-install.
#LocalInstallSubcommand: schema.#CommandRow & {deadline: "1h", argument: #LocalInstallArgument}

#LocalInstallArgument: {
	// Install in this call, whatever the local document says.
	local_install?: bool
}
