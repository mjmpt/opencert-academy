package web

import (
	"net/http"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/i18n"
)

// Every UI language serves the public pages, has its own Terms and Privacy
// Notice (no silent English fallback), and sets lang and dir on <html>.
func TestEveryLanguagePagesAndLegal(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	for _, l := range i18n.Supported {
		for _, name := range []string{"terms", "privacy"} {
			if _, err := legalFS.ReadFile("legal/" + l + "/" + name + ".md"); err != nil {
				t.Errorf("%s: no %s document", l, name)
			}
		}
		for _, p := range []string{"/", "/exams/az-900/", "/exams/az-900/lessons/az900-l-2.3/", "/about/", "/privacy/", "/terms/", "/login/", "/signup/"} {
			resp, body := c.get("/" + l + p)
			if resp.StatusCode != 200 {
				t.Errorf("GET /%s%s = %d", l, p, resp.StatusCode)
				continue
			}
			head := `<html lang="` + i18n.HTMLLang(l) + `" dir="` + i18n.Dir(l) + `"`
			if !strings.Contains(body, head) {
				t.Errorf("/%s%s: missing %s", l, p, head)
			}
		}
	}
}

// A lesson with no translation shows the English text marked as English and
// left to right, with the "not translated yet" notice in the UI language.
// A translated lesson in an RTL language renders natively without fallback.
func TestLessonFallbackInRTL(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	_, body := c.get("/ur/exams/az-900/lessons/az900-l-1.1/")
	if !strings.Contains(body, `dir="rtl"`) {
		t.Error("Urdu page is not right to left")
	}
	if !strings.Contains(body, i18n.T("ur", "lesson.fallback")) {
		t.Error("fallback notice missing")
	}
	if !strings.Contains(body, `class="prose" lang="en" dir="ltr"`) {
		t.Error("English lesson body is not marked lang=en dir=ltr")
	}

	_, arBody := c.get("/ar/exams/az-900/lessons/az900-l-1.1/")
	if !strings.Contains(arBody, `dir="rtl"`) {
		t.Error("Arabic page is not right to left")
	}
	if strings.Contains(arBody, i18n.T("ar", "lesson.fallback")) {
		t.Error("translated Arabic lesson unexpectedly showed fallback notice")
	}
	if strings.Contains(arBody, `class="prose" lang="en" dir="ltr"`) {
		t.Error("translated Arabic lesson body unexpectedly marked lang=en dir=ltr")
	}
}

// The catalog and the course page list the languages a course is written in as
// clickable switcher links.
func TestCourseLanguagesShown(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	cases := []struct {
		url  string
		want string
	}{
		{"/fr/", `href="/setlang?to=en&amp;next=%2f" lang="en" dir="ltr">English</a>`},
		{"/fr/exams/az-900/", `href="/setlang?to=en&amp;next=%2fexams%2faz-900%2f" lang="en" dir="ltr">English</a>`},
	}
	for _, tc := range cases {
		_, body := c.get(tc.url)
		if !strings.Contains(body, `class="clangs"`) || !strings.Contains(body, tc.want) {
			t.Errorf("%s: clickable course language switcher missing %q", tc.url, tc.want)
		}
	}
	c.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, _ := c.get("/setlang?to=en&next=%2fexams%2faz-900%2f")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/en/exams/az-900/" {
		t.Errorf("GET /setlang redirect = %d %q, want 303 /en/exams/az-900/", resp.StatusCode, resp.Header.Get("Location"))
	}
}

// Fallback content on the exam page in an RTL UI language is marked LTR.
func TestExamFallbackInRTL(t *testing.T) {
	e := newEnv(t, false)
	_, body := e.client().get("/ur/exams/dva-c02/")
	if !strings.Contains(body, `dir="rtl"`) {
		t.Error("Urdu page is not right to left")
	}
	if !strings.Contains(body, `class="lead" lang="en" dir="ltr"`) {
		t.Error("English fallback summary is not marked lang=en dir=ltr")
	}
	if !strings.Contains(body, `class="lt" lang="en" dir="ltr"`) {
		t.Error("English fallback syllabus lesson title is not marked lang=en dir=ltr")
	}
}
