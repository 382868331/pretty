package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty009Primary(t *testing.T) {
 got:=string(pretty.Color([]byte(`{"a":1}`),nil));wantContains:="\x1b[";if !strings.Contains(got,wantContains){t.Fatalf("got=%q",got)}
}

func TestTaskPretty009Boundary(t *testing.T) {
 got:=string(pretty.Color([]byte(`[true]`),nil));wantContains:="\x1b[";if !strings.Contains(got,wantContains){t.Fatalf("got=%q",got)}
}
