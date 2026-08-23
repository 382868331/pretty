package pretty

import (
	"testing"
	"reflect"
)

func TestPrettyFilterSequence(t *testing.T) {
	got:=prettyFilterSequence([]int{1,-1,-2,3})
	if !reflect.DeepEqual(got,[]int{1,3}) { t.Fatalf("filtered=%v",got) }
}

func TestPrettyFilterSequenceDoesNotMutateInput(t *testing.T) {
	in:=[]int{1,-1,2}; _=prettyFilterSequence(in)
	if !reflect.DeepEqual(in,[]int{1,-1,2}) { t.Fatalf("input=%v",in) }
}
