package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty002Primary(t *testing.T) {
 got:=string(pretty.PrettyOptions([]byte(`{"a":1}`),&pretty.Options{Width:80,Prefix:"> ",Indent:"  "}));want:="> {\n>   \"a\": 1\n> }\n";if got!=want{t.Fatalf("got=%q want=%q",got,want)}
}
