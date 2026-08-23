package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty001Primary(t *testing.T) {
 got:=string(pretty.Pretty([]byte(`{"a":1}`)));want:="{\n  \"a\": 1\n}\n";if got!=want{t.Fatalf("got=%q want=%q",got,want)}
}

func TestTaskPretty001Boundary(t *testing.T) {
 got:=string(pretty.Pretty([]byte(`[1,2]`)));want:="[1, 2]\n";if got!=want{t.Fatalf("got=%q want=%q",got,want)}
}
