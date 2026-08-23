package pretty

import (
	"testing"

)

func TestPrettyOrderedBounds(t *testing.T) {
	min,max:=prettyOrderedBounds(9,2)
	if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}

func TestPrettyOrderedBoundsKeepsAscendingRange(t *testing.T) {
	min,max:=prettyOrderedBounds(2,9); if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}
