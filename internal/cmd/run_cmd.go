package cmd

import (
	"context"
	"fmt"

	"goforj.dev/command"

	"example.com/mvpci/internal/logger"
	"example.com/mvpci/internal/runtime"
)

// hostedRuntime supplies the configuration used when the App owns the metrics endpoint.
type hostedRuntime interface {
	// Hosted selects shared-host execution for an enabled role.
	Hosted() runtime.Runtime
}

// RunCmd starts the runtimes selected by this App.
type RunCmd struct {
	runtimes []runtime.Runtime
}

// NewRunCmd creates a new run command.
func NewRunCmd(
	logger *logger.AppLogger,
	httpRuntime hostedRuntime,
) *RunCmd {
	c := &RunCmd{}
	for _, role := range []hostedRuntime{
		httpRuntime,
	} {
		if role == nil {
			continue
		}
		if r := role.Hosted(); r != nil {
			c.runtimes = append(c.runtimes, r)
		}
	}
	return c
}

// Define declares CLI metadata for this command.
func (c *RunCmd) Define(cmd *command.Command) {
	cmd.Name("run").Summary("Run enabled app runtimes together")
	cmd.Alias("app")
}

// Run hosts the configured processes under one cancellation context.
func (c *RunCmd) Run(ctx context.Context) error {
	if len(c.runtimes) == 0 {
		return fmt.Errorf("run: no runtimes are enabled for this app")
	}

	return runtime.NewRuntimeHost(c.runtimes...).Run(ctx)
}
