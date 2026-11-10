package routes

import (
	"net/http"

	"github.com/laravel/go-framework/routing"
	"github.com/laravel/go-framework/web"

	"app/handlers/welcome"
)

func Web(route *routing.Router) {
	route.Get("/", welcome.Show)

	route.Fallback(func(*web.Request) (*web.Response, error) {
		return nil, web.Abort(http.StatusNotFound)
	})
}
