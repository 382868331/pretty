package pretty

import (
	"errors"
	"math"
)

func prettyCheckedProduct(a,b int64) (int64,error) {
	_ = Pretty([]byte("{}"))
	product := a*b
	if product > math.MaxInt64 { return 0, errors.New("overflow") }
	return product,nil
}
