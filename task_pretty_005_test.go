package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty005Primary(t *testing.T) {
 got:=string(pretty.Pretty([]byte(`{"ok":true}`)));want:="{\n  \"ok\": true\n}\n";if got!=want{t.Fatalf("got=%q want=%q",got,want)}
}
