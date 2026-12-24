package monitoring

import (
	"context"

	"goforj.dev/command"
	"goforj.dev/console"
)

// PollCmd manually enqueues one immediate poll cycle across monitors.
type PollCmd struct {
	MonitorID string
	Sync      bool
	JSON      bool
}

// Define declares CLI metadata for this command.
func (c *PollCmd) Define(cmd *command.Command) {
	cmd.Name("monitor:poll").Summary("Run or enqueue one polling cycle (supports --monitor, --sync, --json)")
	cmd.Flag(&c.MonitorID).Help("Optional monitor id to poll instead of all enabled monitors")
	cmd.Flag(&c.Sync).Help("Run checks synchronously in-process and wait for completion")
	cmd.Flag(&c.JSON).Help("Print command result as JSON")
}

// NewPollCmd creates a new PollCmd.
func NewPollCmd() *PollCmd {
	return &PollCmd{}
}

// Run executes the command.
func (c *PollCmd) Run(ctx context.Context) error {
	console.Warnf("monitor:poll is available only when Demo App, Database, and Jobs components are enabled")
	return nil
}
