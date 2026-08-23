package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty011Primary(t *testing.T) {
 got:=pretty.Spec([]byte(`{/*c*/"a":1}`));actual:=json.Valid(got);want:=true;if actual!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty011Boundary(t *testing.T) {
 got:=pretty.Spec([]byte("[1,/* c */2]"));actual:=json.Valid(got);want:=true;if actual!=want{t.Fatalf("got=%q",got)}
}
