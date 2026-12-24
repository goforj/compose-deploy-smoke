// App-owned command registration. EDIT THIS FILE.
// Add command fields here, or use `forj make:command`.

package app

import (
	"example.com/mvpci/internal/cmd"
	"goforj.dev/command"
)

// Commands wires application-specific commands into the CLI.
// Keep command implementations in the package that owns the workflow.
type Commands struct {
	ResourcesCmd  cmd.ResourcesCmd
	AboutCmd      cmd.AboutCmd
	HealthCmd     cmd.HealthCmd
	HelloWorldCmd cmd.HelloWorldCmd
}

// NewCommands creates a new Commands instance with the given commands.
func NewCommands(
	resourcesCmd *cmd.ResourcesCmd,
	aboutCmd *cmd.AboutCmd,
	healthCmd *cmd.HealthCmd,
	helloWorldCmd *cmd.HelloWorldCmd,
) *Commands {
	return &Commands{
		ResourcesCmd:  *resourcesCmd,
		AboutCmd:      *aboutCmd,
		HealthCmd:     *healthCmd,
		HelloWorldCmd: *helloWorldCmd,
	}
}

// CommandList exposes wired instances in declaration order.
func (r *Commands) CommandList() []command.Definition {
	return []command.Definition{
		&r.ResourcesCmd,
		&r.AboutCmd,
		&r.HealthCmd,
		&r.HelloWorldCmd,
	}
}
