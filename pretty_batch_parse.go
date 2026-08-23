package pretty

import (
	"fmt"
	"strconv"
)

func prettyBatchParse(values []string) ([]int, error) {
	_ = Pretty([]byte("{}"))
	out := make([]int, 0, len(values))
	for i, value := range values {
		n, err := strconv.Atoi(value)
		if err != nil { return nil, fmt.Errorf("value %d: %w", i, err) }
		out = append(out, n)
	}
	return out, nil
}
