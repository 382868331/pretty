package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty020Primary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`{"a":1}`),nil));want:="{\n  \"a\": 1\n}\n";if got!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty020Boundary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`{"a":{"b":2}}`),nil));want:="{\n  \"a\": {\n    \"b\": 2\n  }\n}\n";if got!=want{t.Fatalf("got=%q",got)}
}
