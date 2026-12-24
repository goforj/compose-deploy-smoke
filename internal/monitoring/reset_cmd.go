package monitoring

import (
	"goforj.dev/command"

	"goforj.dev/console"
)

// ResetCmd clears monitoring tables.
type ResetCmd struct {
	Confirm bool
}

// Define declares CLI metadata for this command.
func (c *ResetCmd) Define(cmd *command.Command) {
	cmd.Name("monitor:reset").Summary("Delete all monitor, check, and incident records")
	cmd.Flag(&c.Confirm).Help("Confirm destructive reset")
}

// NewResetCmd creates a new ResetCmd.
func NewResetCmd() *ResetCmd {
	return &ResetCmd{}
}

// Run executes the command.
func (c *ResetCmd) Run() error {
	console.Warnf("monitor:reset is available only when Demo App and Database components are enabled")
	return nil
}
