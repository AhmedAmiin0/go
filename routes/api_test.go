package routes_test

import (
	"testing"

	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/laraveltest"

	"app/bootstrap"
)

func TestTheVersionIsReported(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())

	client.Get("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}
