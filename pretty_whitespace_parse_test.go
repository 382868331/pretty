package pretty

import (
	"testing"

)

func TestPrettyWhitespaceParse(t *testing.T) {
	got,err:=prettyWhitespaceParse(" 42 ")
	if err!=nil || got!=42 { t.Fatalf("got=%d err=%v",got,err) }
}
