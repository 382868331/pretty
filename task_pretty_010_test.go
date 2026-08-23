package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty010Primary(t *testing.T) {
 got:=pretty.Spec([]byte("{\n//c\n\"a\":1,\n}"));want:=true;actual:=json.Valid(got);if actual!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty010Boundary(t *testing.T) {
 got:=pretty.Spec([]byte("[1,//c\n2,]"));want:=true;actual:=json.Valid(got);if actual!=want{t.Fatalf("got=%q",got)}
}
