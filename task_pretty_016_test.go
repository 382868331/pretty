package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty016Primary(t *testing.T) {
 style:=&pretty.Style{Key:[2]string{"<K>","</K>"},String:[2]string{"<S>","</S>"}};got:=string(pretty.Color([]byte(`{"a":"b"}`),style));want:="{<K>\"a\"</K>:<S>\"b\"</S>}";if got!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty016Boundary(t *testing.T) {
 style:=&pretty.Style{Key:[2]string{"<K>","</K>"},String:[2]string{"<S>","</S>"}};got:=string(pretty.Color([]byte(`{"x":"y"}`),style));want:="{<K>\"x\"</K>:<S>\"y\"</S>}";if got!=want{t.Fatalf("got=%q",got)}
}
