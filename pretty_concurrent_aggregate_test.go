package pretty

import (
	"testing"

)

func TestPrettyConcurrentAggregate(t *testing.T) {
	values := make([]int, 1000); for i := range values { values[i]=1 }
	if got := prettyConcurrentAggregate(values); got != 1000 { t.Fatalf("sum=%d",got) }
}

func TestPrettyConcurrentAggregateHandlesEmptyInput(t *testing.T) {
	if got := prettyConcurrentAggregate(nil); got != 0 { t.Fatalf("empty sum=%d",got) }
}
