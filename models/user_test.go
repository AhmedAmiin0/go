package models_test

import (
	"testing"

	"github.com/laravel/go-framework/db"
	"github.com/laravel/go-framework/laraveltest"
	"github.com/laravel/go-framework/model"

	"app/bootstrap"
	"app/models"
)

func TestUsersCanBeCreated(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)

	user := models.User{Name: "Taylor", Email: "taylor@laravel.com", Password: "secret"}
	if err := model.Create(t.Context(), client.DB(), &user); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "taylor@laravel.com"})
}
