package localinstall

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/ospackage"
	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

func TestTheRepositorySaysWhatThePluginDescribes(t *testing.T) {
	plugintest.Repository(t, plugintest.Start(t, "./cmd/serve", nil))
}

func TestTheCommandTakesTheSwitch(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#LocalInstallArgument": {
		`{}`:                      true,
		`{"local_install":true}`:  true,
		`{"local_install":"yes"}`: false,
		`{"package":["bash"]}`:    false,
	}})
}

// core answers with this local document, and with these packages for one plugin.
type core struct {
	pb.UnimplementedCharlyServer
	document, packages string
}

func (c core) Get(_ context.Context, in *pb.GetInput) (*pb.GetOutput, error) {
	switch string(in.GetGet()) {
	case `{"local_document":{}}`:
		return &pb.GetOutput{Get: []byte(`{"local_document":{"content":"` + base64.StdEncoding.EncodeToString([]byte(c.document)) + `","read":"sha256:` + strings.Repeat("0", 64) + `"}}`)}, nil
	case `{"plugin_package":{}}`:
		return &pb.GetOutput{Get: []byte(`{"plugin_package":{"opencharly/plugin-a":{"package":` + c.packages + `}}}`)}, nil
	}
	return nil, callerror.Errorf("denied", "%s", in.GetGet())
}

// said is what `charly local-install` prints for its config, with the error it ends with.
func said(t *testing.T, c pb.CharlyServer, config, format string) string {
	t.Helper()
	stream, err := plugintest.Start(t, "./cmd/serve", c).Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("a", 32)
	header := `{"call_id":"` + id + `","key":"subcommand:local_install","project":"sha256:` + strings.Repeat("b", 64) + `","deadline":"1m"}`
	input := `{"directory":"/","format":"` + format + `","config":` + config + `}`
	if err := stream.Send(&pb.TerminalFrame{HeaderJson: []byte(header), CallId: id, InputJson: []byte(input)}); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for {
		frame, err := stream.Recv()
		if err == io.EOF {
			return out.String()
		}
		if err != nil {
			return out.String() + err.Error()
		}
		var said struct {
			Chunk *struct{ Data string }
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &said); err != nil {
			t.Fatal(err)
		}
		if said.Chunk != nil {
			data, err := base64.StdEncoding.DecodeString(said.Chunk.Data)
			if err != nil {
				t.Fatal(err)
			}
			out.Write(data)
		}
	}
}

func TestItRefusesWhileTheSwitchIsOff(t *testing.T) {
	const refused = "this host allows no install"
	for document, want := range map[string]string{
		"":                               refused,
		"local_install: false\n":         refused,
		"web: {local_install: true}\n":   refused,
		"local_install: true\n":          "Summary: OS packages installed: 0\n",
		"local_install: [\n":             "the local document: yaml",
		"local_install: true\nweb: {}\n": "Summary: OS packages installed: 0\n",
	} {
		if got := said(t, core{document: document, packages: `["bash"]`}, `{}`, "text"); !strings.Contains(got, want) {
			t.Errorf("%q: %s, want %s", document, got, want)
		}
	}
	if got := said(t, core{document: "", packages: `["bash"]`}, `{"local_install":true}`, "text"); got != "Summary: OS packages installed: 0\n" {
		t.Errorf("with --local-install: %s", got)
	}
	if got := said(t, core{document: "local_install: true\n", packages: `[]`}, `{}`, "json"); got != `{"installed":[]}`+"\n" {
		t.Error(got)
	}
}

func TestAnAnswerWithoutTheStoreIsAnError(t *testing.T) {
	for config, want := range map[string]string{`{}`: "internal: core answered with no `local_document`", `{"local_install":true}`: "internal: core answered with no `plugin_package`"} {
		if got := said(t, empty{}, config, "text"); !strings.Contains(got, want) {
			t.Errorf("%s: %s, want %s", config, got, want)
		}
	}
}

// empty is a core that answers with no store.
type empty struct{ pb.UnimplementedCharlyServer }

func (empty) Get(context.Context, *pb.GetInput) (*pb.GetOutput, error) {
	return &pb.GetOutput{Get: []byte(`{}`)}, nil
}

// TestItInstallsInAContainer installs a real package, so it runs only in a container: as root, or as a user who may use sudo.
func TestItInstallsInAContainer(t *testing.T) {
	if _, err := os.Stat("/run/.containerenv"); err != nil {
		t.Skip("only in a container")
	}
	t.Setenv("PATH", "")
	tree := []spec.OsPackage{"tree"}
	if missing, err := ospackage.Missing(t.Context(), tree); err != nil || !slices.Equal(missing, tree) {
		t.Fatalf("before: %v, %v", missing, err)
	}
	var out strings.Builder
	if err := install(t.Context(), sdk.Command{Format: "json", Stderr: &out}, tree); err != nil {
		t.Fatalf("%s\n%s", err, out.String())
	}
	if missing, err := ospackage.Missing(t.Context(), tree); err != nil || len(missing) != 0 {
		t.Errorf("after: %v, %v", missing, err)
	}
	if err := install(t.Context(), sdk.Command{Format: "json", Stderr: &out}, []spec.OsPackage{"tree", "charly-none"}); err == nil {
		t.Error("a package nobody has was installed")
	} else {
		t.Log(err)
	}
}
