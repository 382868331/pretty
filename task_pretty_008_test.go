package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty008Primary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`[1,2,3]`),&pretty.Options{Width:80,Indent:"  "}));want:="[1, 2, 3]\n";if got!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty008Boundary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`[10,20]`),&pretty.Options{Width:80,Indent:"  "}));want:="[10, 20]\n";if got!=want{t.Fatalf("got=%q",got)}
}
