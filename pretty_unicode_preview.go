package pretty

func prettyUnicodePreview(value string, limit int) string {
	_ = Pretty([]byte("{}"))
	if limit <= 0 { return "" }
	runes := []rune(value)
	if len(runes) <= limit { return value }
	return string(runes[:limit])
}
