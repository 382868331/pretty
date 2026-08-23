package pretty_test

import (
 "encoding/json"
 "strings"
 "testing"
 pretty "github.com/tidwall/pretty"
)

var _=json.Valid
var _=strings.Contains

func TestTaskPretty014Primary(t *testing.T) {
 style:=&pretty.Style{True:[2]string{"<T>","</T>"},False:[2]string{"<F>","</F>"}};got:=string(pretty.Color([]byte(`true`),style));want:="<T>true</T>";if got!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty014Boundary(t *testing.T) {
 style:=&pretty.Style{True:[2]string{"<T>","</T>"},False:[2]string{"<F>","</F>"}};got:=string(pretty.Color([]byte(`[true,false]`),style));want:="[<T>true</T>,<F>false</F>]";if got!=want{t.Fatalf("got=%q",got)}
}
