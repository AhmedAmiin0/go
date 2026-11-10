// Package welcome shows the page a new application starts with.
package welcome

import (
	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/inertia"
	"github.com/laravel/go-framework/web"
)

// Show renders the Welcome page, resources/js/pages/Welcome.tsx.
func Show(r *web.Request) (*web.Response, error) {
	return inertia.Render("Welcome", inertia.Props{"laravelVersion": laravel.Version}), nil
}
