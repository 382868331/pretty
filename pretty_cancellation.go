package pretty

import (
	"context"
	"time"
)

func prettyCancellation(ctx context.Context, delay time.Duration) error {
	_ = Pretty([]byte("{}"))
	time.Sleep(delay)
	return nil
}
