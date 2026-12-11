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

// The first section (scenario) and the fifth (exam focus) get callout
// wrappers by position. Other sections and short documents stay untouched.
func TestCalloutSections(t *testing.T) {
	src := "<h2 id=\"a\">One</h2><p>s1</p><h2>Two</h2><p>s2</p><h2>Three</h2><p>s3</p>" +
		"<h2>Four</h2><p>s4</p><h2>Five</h2><p>s5</p><h2>Six</h2><p>s6</p>"
	got := calloutSections(src)
	for _, want := range []string{
		`<div class="callout-scenario"><h2 id="a">One</h2><p>s1</p></div>`,
		`<div class="callout-exam"><h2>Five</h2><p>s5</p></div>`,
		`<h2>Two</h2><p>s2</p>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	short := "<h2>One</h2><p>x</p><h2>Two</h2>"
	if calloutSections(short) != short {
		t.Errorf("short HTML changed: %s", calloutSections(short))
	}
}
