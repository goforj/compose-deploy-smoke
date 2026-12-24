package monitoring

import (
	"context"

	"goforj.dev/command"
	"goforj.dev/console"
)

// PushTriggerCmd writes a synthetic heartbeat for the push monitor.
type PushTriggerCmd struct {
}

// Define declares CLI metadata for this command.
func (c *PushTriggerCmd) Define(cmd *command.Command) {
	cmd.Name("monitor:push-test-trigger").Summary("Emit a synthetic heartbeat for the push monitor")
}

// NewPushTriggerCmd creates a new PushTriggerCmd.
func NewPushTriggerCmd() *PushTriggerCmd {
	return &PushTriggerCmd{}
}

// Run executes the command.
func (c *PushTriggerCmd) Run(ctx context.Context) error {
	console.Warnf("monitor:push-test-trigger is available only when App, Database, and Jobs components are enabled")
	return nil
}
