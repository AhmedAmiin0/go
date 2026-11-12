package migrations

import (
	"context"

	"github.com/laravel/go-framework/db"
)

func createFeaturesTable(ctx context.Context, tx *db.DB) error {
	return tx.Schema().Create(ctx, "features", func(table *db.Blueprint) {
		table.ID()
		table.String("name")
		table.String("scope")
		table.Text("value")
		table.Timestamps()
		table.Unique("name", "scope")
	})
}
