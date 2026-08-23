package pretty

import (
	"testing"
	"reflect"
)

func TestPrettyBatchParse(t *testing.T) {
	got, err := prettyBatchParse([]string{"10","bad","30"})
	if err == nil || got != nil { t.Fatalf("got=%v err=%v", got, err) }
}
