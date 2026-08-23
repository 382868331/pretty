package pretty

import (
	"testing"

)

func TestPrettyOptionalInput(t *testing.T) {
	got := prettyOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}
