package routes

import (
	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/routing"
	"github.com/laravel/go-framework/web"
)

// API registers the stateless routes, which answer under /api.
func API(route *routing.Router) {
	route.Get("/version", version)
}

func version(*web.Request) (*web.Response, error) {
	return web.JSON(map[string]string{"laravel": laravel.Version}), nil
}
