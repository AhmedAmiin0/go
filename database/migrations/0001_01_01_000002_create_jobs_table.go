package migrations

import (
	"context"

	"github.com/laravel/go-framework/db"
)

func createJobsTable(ctx context.Context, tx *db.DB) error {
	err := tx.Schema().Create(ctx, "jobs", func(table *db.Blueprint) {
		table.ID()
		table.String("queue").Index()
		table.LongText("payload")
		table.Integer("attempts").Default(0)
		table.BigInteger("reserved_at").Nullable()
		table.BigInteger("available_at")
		table.BigInteger("created_at")
	})
	if err != nil {
		return err
	}

	return tx.Schema().Create(ctx, "failed_jobs", func(table *db.Blueprint) {
		table.ID()
		table.String("job_id").Length(36).Unique()
		table.String("connection")
		table.String("queue")
		table.LongText("payload")
		table.LongText("error")
		table.BigInteger("failed_at")
	})
}
