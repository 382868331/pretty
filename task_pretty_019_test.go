package pretty_test

import (
 "testing"
 pretty "github.com/tidwall/pretty"
)

func TestTaskPretty019Primary(t *testing.T) {
 src:=[]byte(` {"a":1} `);got:=pretty.UglyInPlace(src);same:=len(got)>0&&&got[0]==&src[0];want:=true;actual:=same;if actual!=want{t.Fatalf("got=%q",got)}
}

func TestTaskPretty019Boundary(t *testing.T) {
 src:=[]byte(` [1, 2] `);got:=pretty.UglyInPlace(src);same:=len(got)>0&&&got[0]==&src[0];want:=true;actual:=same;if actual!=want{t.Fatalf("got=%q",got)}
}
