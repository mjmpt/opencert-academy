package web

import (
	"net/http"
	"strings"
	"testing"
)

// The certification map is public, even in private preview mode, and works
// in every UI language.
func TestPathsPublic(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	for _, lang := range []string{"en", "ar", "zh-hans"} {
		resp, body := c.get("/" + lang + "/paths/")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", lang, resp.StatusCode)
		}
		if !strings.Contains(body, `class="pathgraph"`) || !strings.Contains(body, "<svg") {
			t.Errorf("%s: no graph", lang)
		}
	}
}

// Choices shape the map: a vendor filter shows only that vendor, a role marks
// its own domain and the adjacent ones, and courses link to our course pages.
func TestPathsChoices(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	_, body := c.get("/en/paths/?vendor=Cisco&role=network&goal=2")
	if strings.Contains(body, ">AZ-900<") {
		t.Error("vendor filter still shows Microsoft")
	}
	if !strings.Contains(body, `href="/en/exams/ccna-v2/"`) {
		t.Error("CCNA does not link to our course")
	}
	if !strings.Contains(body, "CCIE Enterprise Infrastructure") || !strings.Contains(body, `class="beyond"`) {
		t.Error("ladder should list expert steps, greyed out above the goal")
	}
	if !strings.Contains(body, "Adjacent skills") {
		t.Error("adjacent skills missing for a chosen role")
	}
	_, body = c.get("/en/paths/?role=soc")
	if !strings.Contains(body, `class="pg-node on"`) || !strings.Contains(body, `class="pg-node adj"`) {
		t.Error("role should mark its own and adjacent certifications")
	}
	// Unknown values fall back to the defaults instead of failing.
	if resp, _ := c.get("/en/paths/?role=zzz&vendor=<x>&goal=99"); resp.StatusCode != http.StatusOK {
		t.Errorf("bad parameters: status %d", resp.StatusCode)
	}
}

// A course page says where its certification leads.
func TestCoursePageLeads(t *testing.T) {
	e := newEnv(t, false)
	_, body := e.client().get("/en/exams/az-900/")
	if !strings.Contains(body, `id="leads"`) || !strings.Contains(body, "Azure Administrator Associate") {
		t.Error("course page has no next steps from the path data")
	}
}
