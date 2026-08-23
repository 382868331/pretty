package pretty

import (
	"testing"

)

func TestPrettyVersionOrder(t *testing.T) {
	if got:=prettyVersionOrder("1.10","1.9"); got<=0 { t.Fatalf("comparison=%d",got) }
}
