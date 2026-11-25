package listeners

import laravel "github.com/laravel/go-framework"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
}
