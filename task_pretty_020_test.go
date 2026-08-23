package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty020Primary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`{"a":1}`),nil));want:="{\n  \"a\": 1\n}\n";if got!=want{t.Fatalf("got=%q",got)}
}
