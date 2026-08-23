package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty007Primary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`{"a":{"b":1}}`),&pretty.Options{Width:80,Indent:"--"}));want:="{\n--\"a\": {\n----\"b\": 1\n--}\n}\n";if got!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty007Boundary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`[1,[2]]`),&pretty.Options{Width:1,Indent:"."}));want:="[\n.1,\n.[\n..2\n.]\n]\n";if got!=want{t.Fatalf("got=%q",got)}
}
