// Package log is the charly plugin owning the `charly log` command (D-LAW-10): it prints the
// log output of a deployment. It serves the `subcommand:log` key's `run` row on the one
// method table (D-PROTO-1) and answers `describe` with sdk.Meta (D-PROTO-5).
package log

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// Module is the plugin's Go module and the module its describe names (D-PROTO-5).
const Module = "github.com/opencharly/plugin-log"

// NewMeta returns the describe half of this plugin's CharlyServer: the module and the methods per key.
// Core reads the plugin's CUE module from its repository (D-SCH-8).
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: Module}
	d.Method.Subcommand = map[string][]spec.Word{"log": {"run"}}
	return sdk.NewMeta(d)
}

type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor cmd/serve passes to transport.Main.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Run answers the `run` row of `subcommand:log` (D-CLI-8): core reads the command line by the
// plugin's #LogSubcommand definition and hands the parsed arguments under #RunInput.config.
func (server) Run(stream pb.Charly_RunServer) error {
	return sdk.ServeCommandOf(stream, "log", runLog)
}
