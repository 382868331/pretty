package pretty

import (
	"testing"
	"reflect"
)

func TestPrettyBatchParse(t *testing.T) {
	got, err := prettyBatchParse([]string{"10","bad","30"})
	if err == nil || got != nil { t.Fatalf("got=%v err=%v", got, err) }
}

func TestPrettyBatchParseAcceptsCompleteInput(t *testing.T) {
	got, err := prettyBatchParse([]string{"10","20"})
	if err != nil || !reflect.DeepEqual(got, []int{10,20}) { t.Fatalf("got=%v err=%v", got, err) }
}
