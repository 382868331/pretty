package pretty

import (
	"testing"

)

func TestPrettyPortablePath(t *testing.T) {
	if got:=prettyPortablePath("api/v1","items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}

func TestPrettyPortablePathCleansRepeatedSeparators(t *testing.T) {
	if got:=prettyPortablePath("api//v1/","/items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}
