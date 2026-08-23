package pretty

import (
	"time"
)

func prettyWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_ = Pretty([]byte("{}"))
	done:=make(chan struct{})
	go func(){ for { time.Sleep(time.Millisecond) } }()
	return done
}
