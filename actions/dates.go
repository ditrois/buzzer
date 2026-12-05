package actions

import (
	"context"
	"go.laravel.com/date"
	"time"
)

func Today(ctx context.Context) string {
	return date.Now(ctx).In(time.FixedZone("WITA", 8*60*60)).Format("2006-01-02")
}
