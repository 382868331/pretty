package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty006Primary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`{"z":1,"a":2}`),&pretty.Options{Width:80,Indent:"  ",SortKeys:true}));want:="{\n  \"a\": 2,\n  \"z\": 1\n}\n";if got!=want{t.Fatalf("got=%q",got)}
}
