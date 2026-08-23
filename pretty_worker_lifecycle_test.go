package pretty

import (
	"testing"
	"time"
)

func TestPrettyWorkerLifecycle(t *testing.T) {
	stop:=make(chan struct{}); done:=prettyWorkerLifecycle(stop); close(stop)
	select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("worker did not stop") }
}
