package commands

import (
	"context"

	"github.com/laravel/go-framework/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
}
