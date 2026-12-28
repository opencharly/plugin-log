package log

import (
	"context"
	"fmt"

	"github.com/opencharly/plugin-log/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// runLog prints what core's `log` answers for the deployment (D-ROLE-7): the driver of the node streams it.
func runLog(ctx context.Context, c sdk.Command, a params.LogArg) error {
	exec, err := sdk.ExecutorForInvoke(ctx, Module)
	if err != nil {
		return fmt.Errorf("reach the host service: %w", err)
	}
	resolved, err := exec.Project(ctx, string(a.Deployment))
	if err != nil {
		return err
	}
	return exec.Log(ctx, "kind:"+string(resolved.Kind), spec.LogRequest{Identity: a.Deployment, Follow: a.Follow}, c.Stdout, c.Stderr)
}
