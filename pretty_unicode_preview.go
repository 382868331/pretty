package pretty

func prettyUnicodePreview(value string, limit int) string {
	_ = Pretty([]byte("{}"))
	if limit <= 0 { return "" }
	if len(value) <= limit { return value }
	return value[:limit]
}
