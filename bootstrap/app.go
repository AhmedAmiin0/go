// Package bootstrap describes the application: its routes, middleware, and
// error handling.
package bootstrap

import (
	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/config"
	"github.com/laravel/go-framework/inertia"
	"github.com/laravel/go-framework/web"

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
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
	}
}

// share returns the props every Inertia page receives.
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{"name": r.Config().App.Name}, nil
}
