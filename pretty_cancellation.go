package pretty

import (
	"context"
	"time"
)

func prettyCancellation(ctx context.Context, delay time.Duration) error {
	_ = Pretty([]byte("{}"))
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done(): return ctx.Err()
	case <-timer.C: return nil
	}
}
