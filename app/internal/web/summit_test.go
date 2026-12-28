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

// The hosted templates and offline index must use the same versioned
// cover. Subject cards also need drawings before there is a specific exam.
func TestCourseIllustrations(t *testing.T) {
	lib, err := testLibrary()
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{lib: lib}
	if err := s.loadAssets(); err != nil {
		t.Fatal(err)
	}
	styles, err := staticFS.ReadFile("static/summit.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(styles)
	for _, domain := range []string{"workbench", "cloud", "security", "networking", "ai", "development", "business", "monitor", "achievement", "rank"} {
		file := "field-" + domain + ".svg"
		if s.assets[file] == "" || !strings.Contains(css, file) {
			t.Errorf("missing subject drawing %s", file)
		}
	}
	discovery, err := staticFS.ReadFile("static/discovery.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"cloud", "security", "networking", "ai", "development", "business"} {
		file := "field-role-" + role + ".svg"
		if s.assets[file] == "" || !strings.Contains(string(discovery), file) {
			t.Errorf("missing career drawing %s", file)
		}
	}
	seen := map[string]string{}
	for _, exam := range lib.Registry.Exams {
		id := exam.ID
		name := "cover-" + id + ".svg"
		hash := s.assets[name]
		if hash == "" || s.cover(id) != "/static/"+name+"?v="+hash {
			t.Errorf("missing versioned cover for %s", id)
			continue
		}
		if prev := seen[hash]; prev != "" {
			t.Errorf("%s and %s share the same drawing", id, prev)
		}
		seen[hash] = id
		if s.scene(id) != id || !strings.Contains(css, ".scene-"+id+",") && !strings.Contains(css, ".scene-"+id+" ") {
			t.Errorf("missing tint for %s", id)
		}
	}
	delete(s.assets, "cover-az-900.svg")
	for id, want := range map[string]string{"az-900": "cloud", "no-path": "workbench"} {
		if got := s.cover(id); got != s.asset("field-"+want+".svg") {
			t.Errorf("%s fallback = %s, want %s", id, got, want)
		}
	}
}
