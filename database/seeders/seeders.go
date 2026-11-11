// Package seeders holds the application's seeders, which fill the database
// with rows to work with. Give each seeder a file of its own, and add it to
// All.
package seeders

import "github.com/laravel/go-framework/db"

// All are the application's seeders, which db:seed runs in order, such as
// {Name: "roles", Run: roles}.
var All = []db.Seeder{}
