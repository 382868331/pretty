package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty004Primary(t *testing.T) {
 got:=string(pretty.Ugly([]byte(` {"s":"a\" b"} `)));want:=`{"s":"a\" b"}`;if got!=want{t.Fatalf("got=%q want=%q",got,want)}
}

func TestTaskPretty004Boundary(t *testing.T) {
 got:=string(pretty.Ugly([]byte(` {"s":"a\\b"} `)));want:=`{"s":"a\\b"}`;if got!=want{t.Fatalf("got=%q want=%q",got,want)}
}
