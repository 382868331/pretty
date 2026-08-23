package pretty

import (
	"testing"

)

func TestPrettyWhitespaceParse(t *testing.T) {
	got,err:=prettyWhitespaceParse(" 42 ")
	if err!=nil || got!=42 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestPrettyWhitespaceParseRejectsWhitespaceOnly(t *testing.T) {
	if _,err:=prettyWhitespaceParse(" \n\t"); err==nil { t.Fatal("expected empty error") }
}
