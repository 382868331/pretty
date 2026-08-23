package pretty

import (
	"testing"
	"errors"
)

func TestPrettyCleanupError(t *testing.T) {
	want := errors.New("close failed")
	if err := prettyCleanupError(func() error{return nil}, func() error{return want}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}

func TestPrettyCleanupErrorKeepsPrimaryError(t *testing.T) {
	want := errors.New("run failed")
	if err := prettyCleanupError(func() error{return want}, func() error{return errors.New("close")}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}
