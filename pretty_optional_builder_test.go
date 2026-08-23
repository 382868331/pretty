package pretty

import (
	"testing"

)

func TestPrettyOptionalBuilder(t *testing.T) {
	if got:=prettyOptionalBuilder(2); got!=3 { t.Fatalf("value=%d",got) }
}

func TestPrettyOptionalBuilderClampsNegativeInput(t *testing.T) {
	if got:=prettyOptionalBuilder(-2); got!=0 { t.Fatalf("value=%d",got) }
}
