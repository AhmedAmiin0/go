package routes_test

import (
	"testing"

	laravel "github.com/laravel/go-framework"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}

func TestUnknownPagesAreNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").AssertNotFound().AssertInertia("Error").AssertProp("status", 404)
}
