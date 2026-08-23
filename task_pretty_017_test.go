package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty017Primary(t *testing.T) {
 style:=&pretty.Style{Null:[2]string{"<N>","</N>"},True:[2]string{"<T>","</T>"}};got:=string(pretty.Color([]byte(`null`),style));want:="<N>null</N>";if got!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty017Boundary(t *testing.T) {
 style:=&pretty.Style{Null:[2]string{"<N>","</N>"},True:[2]string{"<T>","</T>"}};got:=string(pretty.Color([]byte(`[null,true]`),style));want:="[<N>null</N>,<T>true</T>]";if got!=want{t.Fatalf("got=%q",got)}
}
