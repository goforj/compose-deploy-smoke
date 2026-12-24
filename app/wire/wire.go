//go:build wireinject
// +build wireinject

// GoForj Wire harness. Edit this file when customizing root assembly.
// Re-rendering can overwrite this file; review local changes before rendering over them.

package wire

import (
	"github.com/goforj/wire"
)

// initializeApplication builds the graph and releases constructed resources if a later provider fails.
func initializeApplication() (App, func(), error) {
	wire.Build(
		serviceSet,
		cmdSet,
		appHttpControllerSet,
		httpServerSet,
		provideAppLogger,
		managerSet,
		NewApplication,
	)

	return App{}, nil, nil
}
