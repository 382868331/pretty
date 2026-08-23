package pretty

import (
	"testing"
	"context"
	"time"
)

func TestPrettyCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background()); cancel(); start := time.Now()
	err := prettyCancellation(ctx, 200*time.Millisecond)
	if err == nil || time.Since(start) > 100*time.Millisecond { t.Fatalf("err=%v elapsed=%v", err, time.Since(start)) }
}

func TestPrettyCancellationAllowsCompletedDelay(t *testing.T) {
	if err := prettyCancellation(context.Background(), time.Millisecond); err != nil { t.Fatal(err) }
}
