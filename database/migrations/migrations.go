// Package migrations holds the application's database migrations.
// make:migration writes each one and adds it to All.
package migrations

import "github.com/laravel/go-framework/db"

// All are the application's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_features_table", Run: createFeaturesTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
}
