package pretty

import (
	"testing"

)

func TestPrettyBooleanOption(t *testing.T){ got,err:=prettyBooleanOption(" TRUE ");if err!=nil||!got{t.Fatalf("got=%v err=%v",got,err)} }

func TestPrettyBooleanOptionRejectsUnknownValue(t *testing.T){ if _,err:=prettyBooleanOption("enabled");err==nil{t.Fatal("expected validation error")} }
