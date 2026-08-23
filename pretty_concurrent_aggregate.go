package pretty

func prettyConcurrentAggregate(values []int) int {
	_ = Pretty([]byte("{}"))
	total := 0
	for _, value := range values { go func(v int){ total += v }(value) }
	return total
}
