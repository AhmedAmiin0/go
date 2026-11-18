package migrations

import (
	"context"

	"github.com/laravel/go-framework/schema"
)

func createFeaturesTable(ctx context.Context) error {
	return schema.Create(ctx, "features", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("scope")
		table.Text("value")
		table.Timestamps()
		table.Unique("name", "scope")
	})
}
