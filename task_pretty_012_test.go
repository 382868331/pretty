package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty012Primary(t *testing.T) {
 got:=pretty.Spec([]byte(`{"a":1,}`));actual:=json.Valid(got);want:=true;if actual!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty012Boundary(t *testing.T) {
 got:=pretty.Spec([]byte(`[1,2,]`));actual:=json.Valid(got);want:=true;if actual!=want{t.Fatalf("got=%q",got)}
}
