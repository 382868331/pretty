package pretty

import (
	"testing"
	"unicode/utf8"
)

func TestPrettyUnicodePreview(t *testing.T) {
	got := prettyUnicodePreview("Go世界",3)
	if !utf8.ValidString(got) || got!="Go世" { t.Fatalf("value=%q valid=%v",got,utf8.ValidString(got)) }
}

func TestPrettyUnicodePreviewKeepsShortText(t *testing.T) {
	if got:=prettyUnicodePreview("世界",5); got!="世界" { t.Fatalf("value=%q",got) }
}
