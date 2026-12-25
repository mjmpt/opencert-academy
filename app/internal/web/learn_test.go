package web

import (
	"regexp"
	"strings"
	"testing"
)

func TestInteractiveLessonRenderingAndIsolation(t *testing.T) {
	c := staticEnv(t).client()

	cases := []struct {
		path string
		want []string
	}{
		{
			path: "/en/exams/az-104/lessons/az104-l-1.1/",
			want: []string{`data-archetype="cloud-ops"`, `data-oca-widget="walkthrough"`, `data-mode="screen"`, `entra-new-group.webp`, `Microsoft Corporation`, `learn.js`},
		},
		{
			path: "/en/exams/rhcsa/lessons/rhcsa-l-1.1/",
			want: []string{`data-archetype="systems-cli"`, `data-oca-widget="walkthrough"`, `data-oca-widget="lab"`, `data-lab-type="terminal"`, `Red Hat, Inc.`, `learn.js`},
		},
		{
			path: "/en/exams/pcep/lessons/pcep-l-1.1.1/",
			want: []string{`data-archetype="dev-code"`, `data-lab-type="code"`, `Python Software Foundation`, `learn.js`},
		},
		{
			path: "/en/exams/ccna-v2/lessons/ccna-l-1.6/",
			want: []string{`data-archetype="net-sec"`, `data-lab-type="subnet"`, `Cisco Systems, Inc.`, `learn.js`},
		},
		{
			path: "/en/exams/itil5f/lessons/itil-l-1.1/",
			want: []string{`data-archetype="gov-mgmt"`, `data-lab-type="branch"`, `PeopleCert`, `learn.js`},
		},
		{
			path: "/en/exams/snow-csa/lessons/snowcsa-l-1.1/",
			want: []string{`data-archetype="cloud-ops"`, `data-lab-type="policy"`, `ServiceNow, Inc.`, `learn.js`},
		},
	}

	var learnURL string
	for _, tc := range cases {
		resp, body := c.get(tc.path)
		if resp.StatusCode != 200 {
			t.Fatalf("%s status %d", tc.path, resp.StatusCode)
		}
		for _, w := range tc.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s missing %q", tc.path, w)
			}
		}
		if strings.Contains(body, "style=") {
			t.Errorf("%s contains forbidden inline style attribute", tc.path)
		}
		if learnURL == "" {
			learnURL = regexp.MustCompile(`/static/[0-9a-f]{12}-learn\.js`).FindString(body)
		}
	}

	if learnURL == "" {
		t.Fatal("missing versioned learn.js asset URL")
	}
	jresp, jbody := c.get(learnURL)
	if jresp.StatusCode != 200 {
		t.Fatalf("%s returned %d", learnURL, jresp.StatusCode)
	}
	for _, bad := range []string{"eval(", "new Function", ".style."} {
		if strings.Contains(jbody, bad) {
			t.Errorf("learn.js contains forbidden pattern %q", bad)
		}
	}
	for _, want := range []string{
		`spec.type === "terminal" && /^ccna-l-/i.test(spec.id || "")`,
		`spec.prompt.replace(/#\s*$/, "")`,
		`deviceName + " · Cisco IOS XE"`,
		`isCiscoIOSXETerminal && spec.prompt ? spec.prompt : "[admin@rhel10 ~]$"`,
		`isCiscoIOSXETerminal ? "Cisco IOS XE" : "RHEL 10 bash"`,
		`isCiscoIOSXETerminal ? "Cisco IOS XE command input" : "Interactive Linux terminal prompt"`,
		`(isCiscoIOSXETerminal ? "" : "bash: ") + cmd + ": command not found"`,
	} {
		if !strings.Contains(jbody, want) {
			t.Errorf("learn.js missing Cisco terminal behavior %q", want)
		}
	}

	// Verify shared course WebP asset is served cleanly
	aresp, _ := c.get("/static/course/az-104/entra-new-group.webp")
	if aresp.StatusCode != 200 {
		t.Fatalf("course asset status %d, want 200", aresp.StatusCode)
	}

	// A lesson with no widgets must not load learn.js.
	_, plain := c.get("/en/exams/az-900/lessons/az900-l-1.2/")
	if strings.Contains(plain, "learn.js") {
		t.Error("plain legacy lesson should not load learn.js")
	}
}
