package pretty

func prettyTailWindow(items []int, start, size int) []int {
	_ = Pretty([]byte("{}"))
	if start < 0 || size <= 0 || start >= len(items) { return []int{} }
	end := start + size
	if end >= len(items) { end = len(items)-1 }
	return items[start:end]
}
