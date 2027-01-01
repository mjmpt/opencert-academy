package web

import (
	"net/http"

	"strings"
	"testing"
)

// The landing page explains the platform before any sign-in, even in private
// mode, while course pages stay behind the sign-in.
func TestLandingIsPublicInPrivateMode(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	c.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	for _, l := range []string{"en", "pt-br", "es"} {
		resp, body := c.get("/" + l + "/")
		if resp.StatusCode != 200 {
			t.Fatalf("GET /%s/ = %d", l, resp.StatusCode)
		}
		for _, want := range []string{`id="about"`, `id="catalog"`, `id="paths"`, `id="faq"`, "AZ-900"} {
			if !strings.Contains(body, want) {
				t.Errorf("/%s/ landing is missing %s", l, want)
			}
		}
		if strings.Contains(body, `name="password"`) {
			t.Errorf("/%s/ landing shows a sign-in form", l)
		}
	}
	if resp, _ := c.get("/en/exams/az-900/lessons/az900-l-1.1/"); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("lesson in private mode without sign-in: %d", resp.StatusCode)
	}
}

func TestLessonPlayerAndProgress(t *testing.T) {
	e := newEnv(t, false)
	anon := e.client()
	_, body := anon.get("/en/exams/az-900/lessons/az900-l-1.1/")
	for _, want := range []string{`class="outline"`, "Lesson 1 of", "Next lesson", "Next checkpoint quiz"} {
		if !strings.Contains(body, want) {
			t.Errorf("lesson page is missing %q", want)
		}
	}
	if strings.Contains(body, `class="kc"`) {
		t.Error("the first lesson should not carry a checkpoint quiz")
	}
	// The lesson that closes the first block carries the quiz for the block.
	lib := e.lib
	c := lib.Course("az-900", "en")
	var cp string
	for _, l := range c.Lessons {
		if covers, _ := c.Checkpoint(l.ID); covers != nil {
			cp = l.ID
			break
		}
	}
	_, body = anon.get("/en/exams/az-900/lessons/" + cp + "/")
	for _, want := range []string{`class="kc"`, "Checkpoint quiz", `class="kc-covers"`} {
		if !strings.Contains(body, want) {
			t.Errorf("checkpoint lesson %s is missing %q", cp, want)
		}
	}
	if strings.Contains(body, "/done/") {
		t.Error("signed-out visitors should not get the done form")
	}

	ana := e.client()
	ana.signupAndVerify("ana@example.com", "correct horse battery staple 9")
	if resp := ana.login("ana@example.com", "correct horse battery staple 9"); resp.StatusCode != 200 {
		t.Fatalf("login: %d", resp.StatusCode)
	}
	page := "/en/exams/az-900/lessons/az900-l-1.1/"
	resp, _ := ana.post(page, page+"done/", nil)
	if resp.StatusCode != 200 || resp.Request.URL.Path == page {
		t.Fatalf("done should move to the next lesson, got %d %s", resp.StatusCode, resp.Request.URL.Path)
	}
	_, course := ana.get("/en/exams/az-900/")
	if !strings.Contains(course, "1 of ") {
		t.Errorf("course page does not count the done lesson")
	}
	// Undo removes the mark and stays on the lesson.
	resp, _ = ana.post(page, page+"done/", map[string][]string{"undo": {"1"}})
	if resp.Request.URL.Path != page {
		t.Errorf("undo went to %s", resp.Request.URL.Path)
	}
	if _, course = ana.get("/en/exams/az-900/"); !strings.Contains(course, "0 of ") {
		t.Errorf("undo did not clear the mark")
	}
	// Unknown lessons cannot be marked.
	if resp, _ := ana.post(page, "/en/exams/az-900/lessons/nope/done/", nil); resp.StatusCode != 404 {
		t.Errorf("unknown lesson done: %d", resp.StatusCode)
	}
}

func TestQuickCheckBetweenCheckpoints(t *testing.T) {
	e := newEnv(t, false)
	anon := e.client()
	for _, path := range []string{"az-900/lessons/az900-l-1.1/", "az-104/lessons/az104-l-1.1/"} {
		_, body := anon.get("/en/exams/" + path)
		if !strings.Contains(body, "quick-check") || strings.Count(body, "data-qitem") != 1 ||
			!strings.Contains(body, "Next checkpoint quiz") || !strings.Contains(body, "data-reveal") {
			t.Errorf("%s should have one optional self-check and keep the next checkpoint", path)
		}
	}
}
