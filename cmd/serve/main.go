// Command serve runs the plugin as a process of its own, on the descriptors core hands it (D-PROTO-2).
package main

import (
	localinstall "github.com/opencharly/plugin-local-install"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(localinstall.NewServer()) }
