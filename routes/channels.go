package routes

import (
	"github.com/laravel/go-framework/routing"
	"github.com/laravel/go-framework/web"
)

func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(r *web.Request) (bool, error) {
		return true, nil
	})
}
