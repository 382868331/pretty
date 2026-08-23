package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty013Primary(t *testing.T) {
 style:=&pretty.Style{Number:[2]string{"<N>","</N>"}};got:=string(pretty.Color([]byte(`-12`),style));want:="<N>-12</N>";if got!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty013Boundary(t *testing.T) {
 style:=&pretty.Style{Number:[2]string{"<N>","</N>"}};got:=string(pretty.Color([]byte(`[-0.5]`),style));want:="[<N>-0.5</N>]";if got!=want{t.Fatalf("got=%q",got)}
}
