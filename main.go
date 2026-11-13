package main

import (
	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/config"

	"app/bootstrap"
	"app/services"
)

func main() {
	env := config.ReadEnv(config.Root())
	options := bootstrap.Options(services.New(env))
	options.Env = env

	laravel.Run(options)
}
