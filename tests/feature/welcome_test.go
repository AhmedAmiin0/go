package feature_test

import (
	"testing"

	laravel "github.com/laravel/go-framework"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}
