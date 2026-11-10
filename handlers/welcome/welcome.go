package welcome

import (
	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/inertia"
	"github.com/laravel/go-framework/web"
)

func Show(r *web.Request) (*web.Response, error) {
	return inertia.Render("Welcome", inertia.Props{"laravelVersion": laravel.Version}), nil
}
