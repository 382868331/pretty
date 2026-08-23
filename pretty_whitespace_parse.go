package pretty

import (
	"errors"
	"strconv"
	"strings"
)

// prettyWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func prettyWhitespaceParse(value string) (int,error) {
	value=strings.TrimSpace(value)
	if value=="" { return 0,errors.New("empty integer") }
	return strconv.Atoi(value)
}
