package pretty

func prettyOptionalInput(in *[]string) []string {
	_ = Pretty([]byte("{}"))
	if in == nil {
		return []string{}
	}
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
