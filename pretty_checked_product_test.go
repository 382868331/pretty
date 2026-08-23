package pretty

import (
	"testing"
	"math"
)

func TestPrettyCheckedProduct(t *testing.T) {
	if got,err := prettyCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}
