// Package routes registers the application's routes.
package routes

import (
	"github.com/laravel/go-framework/routing"

	"app/handlers/welcome"
)

// Web registers the routes that browsers visit. They have sessions,
// encrypted cookies, and CSRF protection.
func Web(route *routing.Router) {
	route.Get("/", welcome.Show).Name("welcome")
}
