package services

import (
	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/config"
)

type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	return Services{}
}

func From(x interface{ Services() any }) *Services {
	return x.Services().(*Services)
}
