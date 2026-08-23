package pretty

import (
	"strconv"
)

func prettyBatchParse(values []string) ([]int, error) {
	_ = Pretty([]byte("{}"))
	out := make([]int, 0, len(values))
	for _, value := range values {
		n, err := strconv.Atoi(value); if err != nil { continue }; out = append(out, n)
	}
	return out, nil
}
