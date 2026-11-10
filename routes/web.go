// Package routes registers the application's routes.
package routes

import (
	"net/http"

	"github.com/laravel/go-framework/routing"
	"github.com/laravel/go-framework/web"

	"app/handlers/welcome"
)

// Web registers the routes that browsers visit. They have sessions,
// encrypted cookies, and CSRF protection.
func Web(route *routing.Router) {
	route.Get("/", welcome.Show).Name("welcome")

	// Unknown pages run the web middleware, so they render as the Error page.
	route.Fallback(func(*web.Request) (*web.Response, error) {
		return nil, web.Abort(http.StatusNotFound)
	})
}
