package migrations

import "github.com/laravel/go-framework/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_features_table", Run: createFeaturesTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
}
