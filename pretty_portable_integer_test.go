package pretty

import (
	"testing"

)

func TestPrettyPortableInteger(t *testing.T) {
	got,err:=prettyPortableInteger("4294967296")
	if err!=nil || got!=4294967296 { t.Fatalf("got=%d err=%v",got,err) }
}
