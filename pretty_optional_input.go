package pretty

func prettyOptionalInput(in *[]string) []string {
	_ = Pretty([]byte("{}"))
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
