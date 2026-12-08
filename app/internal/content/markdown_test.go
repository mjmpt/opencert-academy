package content

import (
	"bytes"
	"strings"
	"testing"
)

// Aligned Markdown tables must not produce style attributes: the CSP blocks
// them and the browser logs an error on every lesson that has one.
func TestMarkdownTableAlignNoInlineStyle(t *testing.T) {
	src := "| Left | Middle | Right |\n|:-----|:------:|------:|\n| a | b | c |\n"
	var out bytes.Buffer
	if err := Markdown().Convert([]byte(src), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	if strings.Contains(html, "style=") {
		t.Fatalf("inline style in table HTML: %s", html)
	}
	for _, want := range []string{`align="left"`, `align="center"`, `align="right"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
}
