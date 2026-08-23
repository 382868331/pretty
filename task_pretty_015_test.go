package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty015Primary(t *testing.T) {
 got:=string(pretty.Color([]byte{'"',1,'"'},nil));wantContains:="\\u0001";if !strings.Contains(got,wantContains){t.Fatalf("got=%q",got)}
}

func TestTaskPretty015Boundary(t *testing.T) {
 got:=string(pretty.Color([]byte{'"',2,'"'},nil));wantContains:="\\u0002";if !strings.Contains(got,wantContains){t.Fatalf("got=%q",got)}
}
