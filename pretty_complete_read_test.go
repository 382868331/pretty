package pretty

import (
	"testing"
	"bytes"
	"io"
)

type chunkPrettyCompleteRead struct{ data []byte }
func (r *chunkPrettyCompleteRead) Read(p []byte)(int,error){ if len(r.data)==0{return 0,io.EOF}; n:=1;if len(p)<n{n=len(p)};copy(p,r.data[:n]);r.data=r.data[n:];return n,nil }
func TestPrettyCompleteRead(t *testing.T){ got,err:=prettyCompleteRead(&chunkPrettyCompleteRead{data:[]byte("abcd")},4);if err!=nil||string(got)!="abcd"{t.Fatalf("got=%q err=%v",got,err)} }

func TestPrettyCompleteReadReportsTruncatedInput(t *testing.T) {
	if _,err:=prettyCompleteRead(bytes.NewBufferString("ab"),4); err==nil { t.Fatal("expected short read error") }
}
