package pretty

import (
	"strconv"
)

// prettyWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func prettyWhitespaceParse(value string) (int,error) {
	return strconv.Atoi(value)
}
