// Package bootstrap describes the application: its routes, middleware, and
// error handling.
package bootstrap

import (
	laravel "github.com/laravel/go-framework"

	"app/routes"
)

// Options returns the options that main runs the application with and
// tests build it from.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
	}
}
