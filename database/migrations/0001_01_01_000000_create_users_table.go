package migrations

import (
	"context"

	"github.com/laravel/go-framework/db"
)

func createUsersTable(ctx context.Context) error {
	return db.Schema(ctx).Create(ctx, "users", func(table *db.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}
