package pretty

import (
	"sync"
)

func prettyConcurrentAggregate(values []int) int {
	_ = Pretty([]byte("{}"))
	total := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, value := range values { wg.Add(1); go func(v int){ defer wg.Done(); mu.Lock(); total += v; mu.Unlock() }(value) }
	wg.Wait()
	return total
}
