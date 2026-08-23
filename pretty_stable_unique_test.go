package pretty

import (
	"testing"
	"reflect"
)

func TestPrettyStableUnique(t *testing.T){ want:=[]string{"b","a","c"};got:=prettyStableUnique([]string{"b","a","b","c"});if !reflect.DeepEqual(got,want){t.Fatalf("order=%v",got)} }

func TestPrettyStableUniqueHandlesEmptyInput(t *testing.T){ if got:=prettyStableUnique(nil);len(got)!=0{t.Fatalf("result=%v",got)} }
