package migrations

import (
	"context"

	"github.com/laravel/go-framework/db"
)

func createJobsTable(ctx context.Context) error {
	err := db.Schema(ctx).Create(ctx, "jobs", func(table *db.Blueprint) {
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

	err = db.Schema(ctx).Create(ctx, "failed_jobs", func(table *db.Blueprint) {
		table.ID()
		table.String("job_id").Length(36).Unique()
		table.String("connection")
		table.String("queue")
		table.LongText("payload")
		table.LongText("error")
		table.BigInteger("failed_at")
	})
	if err != nil {
		return err
	}

	err = db.Schema(ctx).Create(ctx, "job_batches", func(table *db.Blueprint) {
		table.String("id").Length(36).Primary()
		table.String("name").Nullable()
		table.Integer("total_jobs")
		table.Integer("pending_jobs")
		table.Integer("failed_jobs")
		table.LongText("options")
		table.BigInteger("created_at")
		table.BigInteger("cancelled_at").Nullable()
		table.BigInteger("finished_at").Nullable()
	})
	if err != nil {
		return err
	}

	return db.Schema(ctx).Create(ctx, "job_batch_jobs", func(table *db.Blueprint) {
		table.String("batch_id").Length(36)
		table.String("job_id").Length(36)
		table.String("status").Length(16)
		table.Primary("batch_id", "job_id")
	})
}
