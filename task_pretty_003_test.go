package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty003Primary(t *testing.T) {
 got:=string(pretty.Ugly([]byte(` { "a" : 1 } `)));want:="{\"a\":1}";if got!=want{t.Fatalf("got=%q want=%q",got,want)}
}
