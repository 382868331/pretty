package pretty

import (
	"path"
)

func prettyPortablePath(base,name string) string {
	if base=="" { return path.Clean("/"+name) }
	return path.Join(base,name)
}
