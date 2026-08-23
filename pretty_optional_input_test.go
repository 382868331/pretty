package pretty

import (
	"testing"

)

func TestPrettyOptionalInput(t *testing.T) {
	got := prettyOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}

func TestPrettyOptionalInputCopyIsIndependent(t *testing.T) {
	in := []string{"a", "b"}; got := prettyOptionalInput(&in); got[0] = "changed"
	if in[0] != "a" { t.Fatalf("copy aliases input: %#v", in) }
}
