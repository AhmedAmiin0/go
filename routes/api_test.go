package routes_test

import (
	"testing"

	laravel "github.com/laravel/go-framework"

	"app/tests"
)

func TestTheVersionIsReported(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}
