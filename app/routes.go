package app

import (
	"example.com/mvpci/internal/hello"
	"goforj.dev/web"
)

// ProvideRoutes mounts the controllers served by this App.
func ProvideRoutes(
	helloController *hello.Controller,
) []web.RouteGroup {
	var routes web.RouteMap

	// API controllers share this prefix and can set middleware on individual routes.
	api := routes.Group("/api/v1")
	api.Mount(helloController.Routes())

	return routes.Groups()
}
