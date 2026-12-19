package web

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/content"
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

// The catalog shows each course's languages as a compact pill (the full
// list stays in the title attribute), and the course page lists them as
// clickable switcher links.
func TestCourseLanguagesShown(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	_, home := c.get("/fr/")
	if !strings.Contains(home, `class="langpill"`) || !strings.Contains(home, `title="`) {
		t.Error("/fr/: catalog language pill missing")
	}
	_, body := c.get("/fr/exams/az-900/")
	want := `href="/setlang?to=en&amp;next=%2fexams%2faz-900%2f" lang="en" dir="ltr">English</a>`
	if !strings.Contains(body, `class="clangs"`) || !strings.Contains(body, want) {
		t.Errorf("/fr/exams/az-900/: clickable course language switcher missing %q", want)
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

func TestTranslatedCatalogAndCourse(t *testing.T) {
	c := staticEnv(t).client()
	_, home := c.get("/pt-br/")
	if !strings.Contains(home, "data-native-filter") || !strings.Contains(home, "<b>PT</b>") || strings.Contains(home, "/exams/dva-c02/") || !strings.Contains(home, "/exams/dva-c03/") {
		t.Error("catalog language or active course selection is wrong")
	}
	_, course := c.get("/pt-br/exams/az-900/")
	for _, want := range []string{"Conceitos de nuvem", "Arquitetura e serviços do Azure", "1 lição ·", "<dd>2026-07-20</dd>", "<dd>700</dd>"} {
		if !strings.Contains(course, want) {
			t.Errorf("missing %q", want)
		}
	}
	_, lesson := c.get("/pt-br/exams/az-900/lessons/az900-l-1.1/")
	if !strings.Contains(lesson, "Conceitos de nuvem") || strings.Contains(lesson, "Describe cloud concepts") {
		t.Error("wrong language in lesson outline")
	}
	_, en := c.get("/en/exams/az-900/")
	if !strings.Contains(en, "Describe cloud concepts") || strings.Contains(en, "Conceitos de nuvem") {
		t.Error("localized render changed the shared registry")
	}
}

// A removed language directory leaves nothing for the per-file checks to
// inspect. Compare the full catalog to the normalized vendor list as well.
func TestVendorStudyLanguages(t *testing.T) {
	lib, err := testLibrary()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range lib.Registry.Exams {
		langs := lib.ActiveCourseLangs(e.ID)
		for _, l := range e.NormalizedLanguages() {
			if e.ArchivedLanguages[l] != "" {
				if slices.Contains(langs, l) {
					t.Errorf("%s still promotes %s", e.ID, l)
				}
				continue
			}
			if !slices.Contains(langs, l) || !i18n.IsSupported(l) {
				t.Errorf("%s: vendor language %s missing from study languages or UI", e.ID, l)
			}
		}
	}
}

func TestArchivedAWSLanguages(t *testing.T) {
	lib, err := testLibrary()
	if err != nil {
		t.Fatal(err)
	}
	c := staticEnv(t).client()
	for id, langs := range map[string][]string{
		"clf-c02":                {"de", "it"},
		"aws-devops-pro":         {"ko"},
		"aws-security-specialty": {"es", "pt-br", "zh-hans"},
		"saa-c03":                {"it"},
	} {
		e := lib.Exam(id)
		if e == nil || !e.TargetForContent || !slices.Contains(lib.ActiveCourseLangs(id), "en") {
			t.Fatalf("%s missing active English course", id)
		}
		for _, lang := range langs {
			if e.ArchivedLanguages[lang] != "2026-12-31" || slices.Contains(lib.ActiveCourseLangs(id), lang) {
				t.Errorf("%s %s archive status", id, lang)
			}
			for _, raw := range e.ActiveExamLanguages() {
				if content.NormalizeLang(raw) == lang {
					t.Errorf("%s still offers %s", id, lang)
				}
			}
			path := "/" + lang + "/exams/" + id + "/"
			_, body := c.get(path)
			if !strings.Contains(body, "data-archived-lang") || !strings.Contains(body, "2026-12-31") {
				t.Errorf("%s missing archive date", path)
			}
			if id == "saa-c03" {
				continue
			} // Italian was never published.
			if !slices.Contains(lib.CourseLangs(id), lang) {
				t.Errorf("%s lost study content", path)
			}
			_, practice := c.get(path + "practice/?mode=learn")
			if !strings.Contains(practice, "/data/q/"+lang+"/"+id+".json") {
				t.Errorf("%s missing practice bank", path)
			}
		}
	}
}
