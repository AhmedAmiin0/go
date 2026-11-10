package routes_test

import (
	"testing"

	"github.com/laravel/go-framework/laraveltest"

	"app/bootstrap"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())

	client.Get("/").AssertOK().AssertSee("Let's get started")
}

func TestUnknownPagesAreNotFound(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())

	client.Get("/missing").AssertNotFound()
}
