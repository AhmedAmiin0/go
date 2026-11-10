package main

import (
	laravel "github.com/laravel/go-framework"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
