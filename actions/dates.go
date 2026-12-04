package actions

import (
	"context"

	"go.laravel.com/date"
)

// LatestDay returns the last day that something can have happened on, as it may already be tomorrow where the user is.
func LatestDay(ctx context.Context) date.Date {
	return date.Today(ctx).AddDays(1)
}
