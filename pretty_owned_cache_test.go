package pretty

import (
	"testing"

)

func TestPrettyOwnedCache(t *testing.T){ c:=NEWPrettyOwnedCache();in:=[]byte("abc");c.Put("k",in);in[0]='x';if got:=string(c.Get("k"));got!="abc"{t.Fatalf("cached=%q",got)} }
