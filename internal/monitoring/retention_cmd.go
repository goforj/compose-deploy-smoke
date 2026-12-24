package monitoring

import (
	"context"

	"goforj.dev/command"

	"goforj.dev/console"
)

// RetentionCmd runs retention downsampling + truncation for monitoring data.
type RetentionCmd struct {
	DryRun bool
	Now    string
	JSON   bool
}

// Define declares CLI metadata for this command.
func (c *RetentionCmd) Define(cmd *command.Command) {
	cmd.Name("monitor:retention").Summary("Run monitoring retention downsample + truncation")
	cmd.Flag(&c.DryRun).Help("Preview work without writing/deleting data")
	cmd.Flag(&c.Now).Help("Optional RFC3339 time override for deterministic runs")
	cmd.Flag(&c.JSON).Help("Print command result as JSON")
}

// NewRetentionCmd creates a new RetentionCmd.
func NewRetentionCmd() *RetentionCmd {
	return &RetentionCmd{}
}

// Run executes the command.
func (c *RetentionCmd) Run(ctx context.Context) error {
	console.Warnf("monitor:retention is available only when Demo App and Database components are enabled")
	return nil
}
