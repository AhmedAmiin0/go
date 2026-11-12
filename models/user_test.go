package models_test

import (
	"testing"

	"github.com/laravel/go-framework/db"
	"github.com/laravel/go-framework/hash"
	"github.com/laravel/go-framework/laraveltest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
)

func TestUsersCanBeCreated(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)

	user := client.Create(factories.User, func(u *models.User) { u.Email = "taylor@laravel.com" })

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "taylor@laravel.com"})
	if !hash.Check("password", user.Password) {
		t.Error("the user's password isn't a hash of \"password\"")
	}
}

func TestUnverifiedUsersHaveNoVerificationTime(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)

	user := client.Create(factories.User, factories.Unverified)

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}
