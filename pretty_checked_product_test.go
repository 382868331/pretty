package pretty

import (
	"testing"
	"math"
)

func TestPrettyCheckedProduct(t *testing.T) {
	if got,err := prettyCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestPrettyCheckedProductMultipliesSafeValues(t *testing.T) {
	if got,err := prettyCheckedProduct(12,11); err!=nil || got!=132 { t.Fatalf("got=%d err=%v",got,err) }
}
