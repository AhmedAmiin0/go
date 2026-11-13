package services

import "github.com/laravel/go-framework/config"

type Services struct{}

func New(env *config.Env) Services {
	return Services{}
}

func From(x interface{ Services() any }) *Services {
	return x.Services().(*Services)
}
