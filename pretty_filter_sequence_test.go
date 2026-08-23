package pretty

import (
	"testing"
	"reflect"
)

func TestPrettyFilterSequence(t *testing.T) {
	got:=prettyFilterSequence([]int{1,-1,-2,3})
	if !reflect.DeepEqual(got,[]int{1,3}) { t.Fatalf("filtered=%v",got) }
}
