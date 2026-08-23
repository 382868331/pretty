package pretty

import (
	"time"
)

func prettyWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_ = Pretty([]byte("{}"))
	done:=make(chan struct{})
	go func(){
		defer close(done)
		ticker:=time.NewTicker(time.Millisecond); defer ticker.Stop()
		for { select { case <-stop: return; case <-ticker.C: } }
	}()
	return done
}
