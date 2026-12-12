package web

import (
	"net/http"
	"strings"
	"testing"
)

// The certification paths page is public, even in private preview mode, and
// works in every UI language.
func TestPathsPublic(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	for _, lang := range []string{"en", "ar", "zh-hans"} {
		resp, body := c.get("/" + lang + "/paths/")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", lang, resp.StatusCode)
		}
		if !strings.Contains(body, `class="ptrack"`) || !strings.Contains(body, `class="prole sel"`) {
			t.Errorf("%s: no vendor tracks or role choice", lang)
		}
	}
}

// Choices shape the tracks: a vendor shows only that vendor, a role marks its
// own domain and the adjacent ones, and courses link to our course pages.
func TestPathsChoices(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	_, body := c.get("/en/paths/?vendor=Cisco")
	// The search palette lists every course on every page (as data-href
	// buttons), so check for a real track link instead of the bare code.
	if strings.Contains(body, ` href="/en/exams/az-900/"`) {
		t.Error("vendor filter still shows Microsoft")
	}
	if !strings.Contains(body, ` href="/en/exams/ccna-v2/"`) {
		t.Error("CCNA does not link to our course")
	}
	if !strings.Contains(body, "CCIE Enterprise Infrastructure") {
		t.Error("track should list the expert steps")
	}
	if !strings.Contains(body, `aria-current="page">Cisco`) {
		t.Error("the chosen vendor is not marked")
	}
	_, body = c.get("/en/paths/?role=soc")
	if !strings.Contains(body, `class="ptile pt-on course`) || !strings.Contains(body, `class="ptile pt-adj`) {
		t.Error("role should mark its own and adjacent certifications")
	}
	if strings.Count(body, `class="pt-start"`) == 0 {
		t.Error("no suggested starting course")
	}
	if !strings.Contains(body, "Adjacent skills") {
		t.Error("adjacent skills missing for a chosen role")
	}
	// The business role (added for the business course set) marks its own
	// domain on and shows cloud and AI as adjacent.
	_, body = c.get("/en/paths/?role=business")
	if !strings.Contains(body, `href="/en/exams/itil5f/"`) || !strings.Contains(body, `class="ptile pt-on course`) {
		t.Error("business role does not mark its courses")
	}
	if !strings.Contains(body, "Business systems, service and projects") {
		t.Error("business role missing from the role choices")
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
