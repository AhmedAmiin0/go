package main

import (
	"context"
	"fmt"
	"os"

	laravel "github.com/laravel/go-framework"

	"app/bootstrap"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	app, err := laravel.New(bootstrap.Options())
	if err != nil {
		return err
	}

	return app.Run(context.Background())
}
