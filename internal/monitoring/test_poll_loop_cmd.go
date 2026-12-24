package monitoring

import (
	"context"

	"goforj.dev/command"

	"goforj.dev/console"
)

// TestPollLoopCmd repeatedly triggers monitor polling to validate queue drain behavior.
type TestPollLoopCmd struct {
	Count     int
	SleepMs   int
	MonitorID string
	Sync      bool
	JSON      bool
}

// Define declares CLI metadata for this command.
func (c *TestPollLoopCmd) Define(cmd *command.Command) {
	cmd.Name("test:monitor-poll-loop").Summary("Stress polling by repeatedly triggering monitor poll cycles")
	cmd.Flag(&c.Count).Help("Number of poll cycles to trigger").Default(10)
	cmd.Flag(&c.SleepMs).Help("Pause in milliseconds between cycles").Default(250)
	cmd.Flag(&c.MonitorID).Help("Optional monitor id to target instead of all enabled monitors")
	cmd.Flag(&c.Sync).Help("Run each cycle synchronously in-process")
	cmd.Flag(&c.JSON).Help("Print command result as JSON")
}

// NewTestPollLoopCmd creates a new TestPollLoopCmd.
func NewTestPollLoopCmd() *TestPollLoopCmd {
	return &TestPollLoopCmd{}
}

// Run executes the command.
func (c *TestPollLoopCmd) Run(ctx context.Context) error {
	console.Warnf("test:monitor-poll-loop is available only when Demo App, Database, and Jobs components are enabled")
	return nil
}
