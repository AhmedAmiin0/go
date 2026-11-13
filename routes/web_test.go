package routes_test

import (
	"testing"

	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/laraveltest"

	"app/bootstrap"
	"app/services"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(services.Services{}))

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}

func TestUnknownPagesAreNotFound(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(services.Services{}))

	client.Get("/missing").AssertNotFound().AssertInertia("Error").AssertProp("status", 404)
}
