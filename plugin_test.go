package log

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// fakeCore answers `project` for the deployment app, of kind pod, and `log` with one line on each stream.
type fakeCore struct {
	pb.UnimplementedCharlyServer
	asked []string
	fails bool
}

func (c *fakeCore) Project(_ context.Context, in *pb.ProjectInput) (*pb.ProjectOutput, error) {
	var request struct {
		Identity string `json:"identity"`
	}
	if err := json.Unmarshal(in.GetProject(), &request); err != nil {
		return nil, err
	}
	if request.Identity != "app" {
		return nil, callerror.Answer(callerror.Errorf("not_found", "no node %s", request.Identity))
	}
	answer, err := json.Marshal(spec.Resolved{Kind: "pod", Digest: spec.Digest("sha256:" + strings.Repeat("a", 64))})
	return &pb.ProjectOutput{Project: answer}, err
}

func (c *fakeCore) Log(in *pb.LogInput, to pb.Charly_LogServer) error {
	var header spec.CallHeader
	if err := json.Unmarshal(in.GetHeaderJson(), &header); err != nil {
		return err
	}
	c.asked = append(c.asked, string(header.Key)+" "+string(in.GetLog()))
	if c.fails {
		return callerror.Answer(callerror.Errorf("unavailable", "the engine gives no log"))
	}
	for stream, line := range map[string]string{"stdout": "served\n", "stderr": "warned\n"} {
		arm := `{"chunk":{"stream":"` + stream + `","data":"` + base64.StdEncoding.EncodeToString([]byte(line)) + `"}}`
		if err := to.Send(&pb.StreamFrame{StreamJson: []byte(arm)}); err != nil {
			return err
		}
	}
	return to.Send(&pb.StreamFrame{ReplyJson: []byte(`{}`)})
}

func dialed(t *testing.T, register func(*grpc.Server)) *grpc.ClientConn {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	register(server)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// pluginWithHost serves the plugin with core's connection in the context of its call.
type pluginWithHost struct {
	pb.CharlyServer
	core *grpc.ClientConn
}

func (p pluginWithHost) Run(stream pb.Charly_RunServer) error {
	return p.CharlyServer.Run(runWithHost{stream, p.core})
}

type runWithHost struct {
	pb.Charly_RunServer
	core *grpc.ClientConn
}

func (s runWithHost) Context() context.Context {
	return sdk.ContextWithExecutor(s.Charly_RunServer.Context(), sdk.NewInProcExecutor(pb.NewCharlyClient(s.core), Module))
}

// ran drives the `run` row with config and returns what the command printed and its exit status.
func ran(t *testing.T, core *fakeCore, config string) (stdout, stderr string, status int) {
	t.Helper()
	conn := dialed(t, func(s *grpc.Server) { pb.RegisterCharlyServer(s, core) })
	plugin := pb.NewCharlyClient(dialed(t, func(s *grpc.Server) { pb.RegisterCharlyServer(s, pluginWithHost{NewServer(), conn}) }))

	var words spec.Opaque
	if err := json.Unmarshal([]byte(config), &words); err != nil {
		t.Fatal(err)
	}
	header := []byte(`{"call_id":"` + strings.Repeat("a", 32) + `","key":"subcommand:log","project":"sha256:` + strings.Repeat("b", 64) + `","deadline":"1m"}`)
	ctx := sdk.ContextWithCallHeader(t.Context(), header)
	var out, errs strings.Builder
	err := sdk.NewInProcExecutor(plugin, "").RunCommand(ctx, "subcommand:log",
		spec.RunInput{Config: words, Directory: spec.Directory(t.TempDir()), Format: "text"}, sdk.CommandIO{Stdout: &out, Stderr: &errs})
	var exit *sdk.ExitCodeError
	switch {
	case errors.As(err, &exit):
		status = exit.Code
	case err != nil:
		t.Fatalf("run %s: %v", config, err)
	}
	return out.String(), errs.String(), status
}

func TestLogPrintsBothStreams(t *testing.T) {
	core := &fakeCore{}
	out, errs, status := ran(t, core, `{"deployment":"app","follow":true}`)
	if status != 0 || out != "served\n" || errs != "warned\n" {
		t.Fatalf("status %d, stdout %q, stderr %q", status, out, errs)
	}
	if len(core.asked) != 1 || core.asked[0] != `kind:pod {"identity":"app","follow":true}` {
		t.Fatalf("core was asked %v", core.asked)
	}
}

func TestAFailedLogIsReported(t *testing.T) {
	out, errs, status := ran(t, &fakeCore{fails: true}, `{"deployment":"app","follow":false}`)
	if status != 1 || out != "" || !strings.Contains(errs, "the engine gives no log") {
		t.Fatalf("status %d, stdout %q, stderr %q", status, out, errs)
	}
}

func TestAnUnknownDeploymentHasNoLog(t *testing.T) {
	core := &fakeCore{}
	_, errs, status := ran(t, core, `{"deployment":"nope","follow":false}`)
	if status != 1 || !strings.Contains(errs, "no node nope") || len(core.asked) != 0 {
		t.Fatalf("status %d, stderr %q, core was asked %v", status, errs, core.asked)
	}
}
