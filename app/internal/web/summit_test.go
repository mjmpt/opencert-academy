package web

import (
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/i18n"
)

// Every surface uses the same shell in each language. The course player
// and dashboard have their own assets and must still work when saved offline.
func TestSummitSurfaces(t *testing.T) {
	c := staticEnv(t).client()
	for _, lang := range i18n.Supported {
		for _, page := range []struct{ path, css, control string }{
			{"/", "discovery", `id="catalog"`},
			{"/my/", "dashboard", "data-dashboard"},
			{"/paths/", "discovery", "data-planner"},
			{"/progress/", "summit", "data-load"},
			{"/exams/az-104/", "study", "data-summit-save"},
			{"/exams/az-104/practice/", "study", "data-practice"},
		} {
			path := "/" + lang + page.path
			resp, body := c.get(path)
			if resp.StatusCode != 200 {
				t.Errorf("%s returned %d", path, resp.StatusCode)
				continue
			}
			for _, want := range []string{
				"-style.css", "-boot.js", "-app.js", "-summit.css", "-summit.js", "-" + page.css + ".css",
				page.control, "/" + lang + "/progress/#bookmarks", "/" + lang + "/my/#tests",
				"/" + lang + "/my/#labs", `class="disclaimer"`, `data-section="settings"`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("%s missing %s", path, want)
				}
			}
		}
	}
}

func TestSummitAccountNavigation(t *testing.T) {
	c := newEnv(t, false).client()
	_, body := c.get("/en/")
	for _, href := range []string{"/en/signup/", "/en/login/", "/en/contact/"} {
		if !strings.Contains(body, `href="`+href+`"`) {
			t.Errorf("missing signed-out link to %s", href)
		}
	}
	for _, marker := range []string{"/progress/", `data-section="labs"`, "data-xp"} {
		if strings.Contains(body, marker) {
			t.Errorf("hosted guest saw browser-only control %s", marker)
		}
	}
}

// A translated course, dashboard and search result should identify a course
// by the same drawing. A new domain needs an asset before it can be used.
func TestCourseIllustrations(t *testing.T) {
	lib, err := testLibrary()
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{lib: lib}
	for id, want := range map[string]string{
		"az-900": "cloud", "az-104": "servers", "ccna-v2": "networking",
		"secplus-v8": "security", "rhcsa": "systems", "pcep": "python",
		"dp-900": "data", "pmp": "business", "ai-300": "models",
		"no-path": "workbench",
	} {
		if got := s.scene(id); got != want {
			t.Errorf("%s drawing = %s, want %s", id, got, want)
		}
	}
	css, err := staticFS.ReadFile("static/summit.css")
	if err != nil {
		t.Fatal(err)
	}
	drawings := map[string]bool{"workbench": true}
	for _, exam := range lib.Registry.Exams {
		drawings[s.scene(exam.ID)] = true
	}
	for name := range drawings {
		filename := "field-" + name + ".svg"
		if _, err := staticFS.ReadFile("static/" + filename); err != nil {
			t.Error(err)
		}
		if !strings.Contains(string(css), ".scene-"+name+" ") || !strings.Contains(string(css), filename) {
			t.Errorf("missing artwork rule for %s", name)
		}
	}
}
