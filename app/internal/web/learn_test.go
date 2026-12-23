package web

import (
	"regexp"
	"strings"
	"testing"
)

func TestInteractiveLessonRenderingAndIsolation(t *testing.T) {
	c := staticEnv(t).client()

	// Upgraded interactive lesson loads learn.js lazily, sets archetype, renders trademark footer, and has no inline styles.
	resp, body := c.get("/en/exams/rhcsa/lessons/rhcsa-l-1.1/")
	if resp.StatusCode != 200 {
		t.Fatalf("rhcsa lesson status %d", resp.StatusCode)
	}
	for _, want := range []string{
		`data-archetype="systems-cli"`,
		`data-oca-widget="walkthrough"`,
		`data-oca-widget="lab"`,
		`data-lab-type="terminal"`,
		`class="oca-tm-note"`,
		`Red Hat, Inc.`,
		`learn.js`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rhcsa lesson missing %q", want)
		}
	}
	if strings.Contains(body, "style=") {
		t.Error("rhcsa lesson contains forbidden inline style attribute")
	}

	// Verify learn.js asset is served and contains no eval/Function calls.
	m := regexp.MustCompile(`/static/[0-9a-f]{12}-learn\.js`).FindString(body)
	if m == "" {
		t.Fatal("missing versioned learn.js asset URL")
	}
	jresp, jbody := c.get(m)
	if jresp.StatusCode != 200 {
		t.Fatalf("%s returned %d", m, jresp.StatusCode)
	}
	for _, bad := range []string{"eval(", "new Function", ".style."} {
		if strings.Contains(jbody, bad) {
			t.Errorf("learn.js contains forbidden pattern %q", bad)
		}
	}

	// Plain legacy lesson must not load learn.js.
	_, plain := c.get("/en/exams/az-900/lessons/az900-l-1.1/")
	if strings.Contains(plain, "learn.js") {
		t.Error("plain legacy lesson should not load learn.js")
	}
}
