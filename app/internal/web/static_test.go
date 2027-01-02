package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/store"
)

func TestStaticQuestionFileMarksOnlySavedWithdrawnQuestions(t *testing.T) {
	data, err := json.Marshal(staticQuestionFile{
		Questions: []staticQuestion{{ID: "active"}},
		Saved:     []staticQuestion{{ID: "withdrawn", Withdrawn: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Questions []map[string]any `json:"questions"`
		Saved     []map[string]any `json:"saved"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if _, present := file.Questions[0]["w"]; present {
		t.Fatal("active question JSON unexpectedly exposes withdrawal flag")
	}
	if file.Saved[0]["w"] != true {
		t.Fatal("saved question JSON is missing withdrawal flag")
	}
}

func staticEnv(t *testing.T) *env {
	t.Helper()
	return newEnvWith(t, false, func(c *Config) {
		c.Static = true
		c.Repo = "https://example.test/repo"
	})
}

// TestStaticPages checks the pages that exist only in the browser edition.
func TestStaticPages(t *testing.T) {
	c := staticEnv(t).client()
	for path, want := range map[string]string{
		"/en/exams/clf-c02/practice/": `data-practice="clf-c02"`,
		"/en/progress/":               `data-progress-page`,
		"/en/my/":                     `data-my`,
		"/en/paths/vendor-cisco/":     `class="pchip sel" href="/en/paths/vendor-cisco/" aria-current="page"`,
		"/en/exams/clf-c02/":          `data-offline`,
		"/en/":                        `data-resume`,
	} {
		resp, body := c.get(path)
		if resp.StatusCode != 200 {
			t.Errorf("%s: status %d", path, resp.StatusCode)
			continue
		}
		if strings.Contains(body, "#desktop-app") || strings.Contains(body, "example.test/repo/releases") {
			t.Errorf("%s: unexpected download link", path)
		}
		if path == "/en/progress/" && !strings.Contains(body, "Save a course once") {
			t.Error("progress page lacks offline study guidance")
		}
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %s", path, want)
		}
		if !strings.Contains(body, `http-equiv="Content-Security-Policy"`) {
			t.Errorf("%s: no CSP meta element", path)
		}
		if strings.Contains(body, "/setlang?") || strings.Contains(body, "/settheme?") {
			t.Errorf("%s: links to a server-only route", path)
		}
		if strings.Contains(body, "/login/") || strings.Contains(body, "/contact/") {
			t.Errorf("%s: links to login or contact", path)
		}
	}
	resp, missing := c.get("/en/exams/no-such-course/")
	if resp.StatusCode != 404 || strings.Contains(missing, "/login/") ||
		!strings.Contains(missing, `href="/en/"`) || !strings.Contains(missing, `class="disclaimer"`) ||
		!strings.Contains(missing, "Content-Security-Policy") {
		t.Error("static 404 must link to the catalog and include the disclaimer and CSP")
	}
	// The practice page asks for questions in the page language only where the
	// course has that language.
	_, body := c.get("/ar/exams/clf-c02/practice/")
	if !strings.Contains(body, "/data/q/ar/clf-c02.json") {
		t.Error("ar practice page does not load the Arabic question file")
	}
}

func TestSharedLessonAssets(t *testing.T) {
	c := staticEnv(t).client()
	const root = "/en/exams/az-900/lessons/"
	_, first := c.get(root + "az900-l-1.1/")
	_, second := c.get(root + "az900-l-1.2/")
	for _, inline := range []string{`data-i18n=`, `class="osec"`, `id="tpl-icons"`} {
		if strings.Contains(first, inline) {
			t.Errorf("repeated markup %s", inline)
		}
	}
	for _, want := range []string{`class="prose"`, `data-outline-fallback href="/en/exams/az-900/"`, `class="kc"`} {
		if !strings.Contains(second, want) {
			t.Errorf("missing lesson content %s", want)
		}
	}
	asset := func(name string) string {
		t.Helper()
		path := regexp.MustCompile(`/static/[0-9a-f]{12}-` + regexp.QuoteMeta(name)).FindString(first)
		if path == "" || !strings.Contains(second, path) {
			t.Fatalf("lessons do not share a versioned %s", name)
		}
		resp, body := c.get(path)
		if resp.StatusCode != 200 {
			t.Fatalf("%s returned %d", path, resp.StatusCode)
		}
		return body
	}
	if ui := asset("ui-en.js"); !strings.Contains(ui, `"lesson.complete_next":`) || !strings.Contains(ui, `"palette.label":`) {
		t.Error("missing shared labels")
	}
	if icons := asset("icons.svg"); !strings.Contains(icons, `id="logo"`) || !strings.Contains(icons, `id="check"`) {
		t.Error("missing shared icons")
	}
	if !regexp.MustCompile(`<use href="/static/[0-9a-f]{12}-icons\.svg#logo"/>`).MatchString(first) {
		t.Error("static sprite references should use compact SVG syntax")
	}
	asset("static.js")
	js := asset("outline-en-az-900.js")
	var rows []outlineRow
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(js, "window.ocaOutline="), ";\n")), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) < 3 || rows[0].Section == "" || rows[0].Module == "" || rows[0].Title == "" || rows[2].ID != "az900-l-1.2" || !rows[2].Check {
		t.Error("incomplete course outline")
	}
}

func TestStaticLessonLanguageMenu(t *testing.T) {
	c := staticEnv(t).client()
	lib, err := testLibrary()
	if err != nil {
		t.Fatal(err)
	}
	const course = "/exams/az-900/"
	const lesson = course + "lessons/az900-l-1.1/"
	menuLinks := regexp.MustCompile(`<a role="menuitem" href="/([a-z-]+)` + regexp.QuoteMeta(lesson) + `"`)
	for _, lang := range []string{"en", "pt-br"} {
		resp, body := c.get("/" + lang + lesson)
		if resp.StatusCode != 200 {
			t.Fatalf("%s lesson: status %d", lang, resp.StatusCode)
		}
		var got []string
		for _, m := range menuLinks.FindAllStringSubmatch(body, -1) {
			got = append(got, m[1])
		}
		if want := lib.CourseLangs("az-900"); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s lesson menu = %v, want the exported editions %v", lang, got, want)
		}
	}
	_, body := c.get("/en" + course)
	courseLinks := regexp.MustCompile(`<a role="menuitem" href="/[a-z-]+` + regexp.QuoteMeta(course) + `"`)
	if n := len(courseLinks.FindAllString(body, -1)); n != len(i18n.Supported) {
		t.Errorf("course language menu has %d interface locales, want %d", n, len(i18n.Supported))
	}
}

// TestServerModeUnchanged checks that the hosted site keeps its own routes.
func TestServerModeUnchanged(t *testing.T) {
	c := newEnv(t, false).client()
	_, body := c.get("/en/")
	for _, want := range []string{"/setlang?to=", "/settheme?to="} {
		if !strings.Contains(body, want) {
			t.Errorf("home page lost %s", want)
		}
	}
	if strings.Contains(body, `http-equiv="Content-Security-Policy"`) || strings.Contains(body, "static.js") {
		t.Error("server mode carries browser edition markup")
	}
	if resp, _ := c.get("/en/progress/"); resp.StatusCode != 404 {
		t.Errorf("/en/progress/ in server mode: status %d, want 404", resp.StatusCode)
	}
}

// TestBrowserPrivacy checks that the static site shows the browser-edition
// notice in every interface language, and the hosted site keeps its own.
func TestBrowserPrivacy(t *testing.T) {
	e := staticEnv(t)
	c := e.client()
	for _, l := range i18n.Supported {
		if _, err := legalFS.ReadFile("legal/" + l + "/privacy-browser.md"); err != nil {
			t.Errorf("%s: no privacy-browser.md", l)
			continue
		}
		_, body := c.get("/" + l + "/privacy/")
		if !strings.Contains(body, "oca:progress") || !strings.Contains(body, "GitHub Pages") {
			t.Errorf("/%s/privacy/: not the browser-edition notice", l)
		}
		if strings.Contains(body, "Argon2id") {
			t.Errorf("/%s/privacy/: shows the hosted-service notice", l)
		}
	}
	_, body := newEnv(t, false).client().get("/en/privacy/")
	if strings.Contains(body, "GitHub Pages") || !strings.Contains(body, "Argon2id") {
		t.Error("hosted /en/privacy/ lost its own notice")
	}
}

// TestBrowserTerms checks that the static site shows the browser-edition
// terms in every interface language, and the hosted site keeps its own.
func TestBrowserTerms(t *testing.T) {
	e := staticEnv(t)
	c := e.client()
	for _, l := range i18n.Supported {
		if _, err := legalFS.ReadFile("legal/" + l + "/terms-browser.md"); err != nil {
			t.Errorf("%s: no terms-browser.md", l)
			continue
		}
		_, body := c.get("/" + l + "/terms/")
		if !strings.Contains(body, "GitHub Pages") || !strings.Contains(body, "CC BY-SA") {
			t.Errorf("/%s/terms/: not the browser-edition terms", l)
		}
		if strings.Contains(body, "Create account") {
			t.Errorf("/%s/terms/: shows the hosted-service terms", l)
		}
	}
	_, body := newEnv(t, false).client().get("/en/terms/")
	if strings.Contains(body, "GitHub Pages") || !strings.Contains(body, "Create account") {
		t.Error("hosted /en/terms/ lost its own terms")
	}
}

func TestPathsHref(t *testing.T) {
	p := &Page{Lang: "en", Static: true}
	if got := p.PathsHref("", "HPE Aruba Networking"); got != "/en/paths/vendor-hpe-aruba-networking/" {
		t.Errorf("static vendor link %q", got)
	}
	p.Static = false
	if got := p.PathsHref("", "Cisco"); got != "/en/paths/?vendor=Cisco" {
		t.Errorf("server vendor link %q", got)
	}
}

// TestStaticExport writes the whole site and checks that every internal link
// resolves. It writes the full catalog, so it runs only when
// OCA_TEST_EXPORT=1 (the Pages workflow runs the same check on every build).
func TestStaticExport(t *testing.T) {
	if os.Getenv("OCA_TEST_EXPORT") != "1" {
		t.Skip("set OCA_TEST_EXPORT=1 to run the full export")
	}
	lib, err := testLibrary()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	cfg := Config{BaseURL: "http://example.test", AllowDrafts: true, Static: true, Repo: "https://example.test/repo",
		Secret: []byte("0123456789abcdef0123456789abcdef")}
	srv, err := New(cfg, lib, st, &memMail{}, breachList{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	res, err := srv.Export(out, "/b", func(string, ...any) {})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Missing) > 0 {
		t.Fatalf("%d broken internal links, first: %s", len(res.Missing), res.Missing[0])
	}
	for _, f := range []string{"index.html", "404.html", "sw.js", "manifest.webmanifest", "static/icon-512.png", "data/c/en.json", "en/exams/clf-c02/practice/index.html", ".well-known/security.txt"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	for _, file := range []string{"index.html", "404.html"} {
		page, err := os.ReadFile(filepath.Join(out, file))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(page), "Content-Security-Policy") || !strings.Contains(string(page), `class="disclaimer"`) {
			t.Errorf("%s missing CSP or trademark disclaimer", file)
		}
	}
	// Saved courses must include the outline and, for untranslated courses,
	// the dictionary of the fallback language under the same base path.
	for _, lang := range i18n.Supported {
		data, err := os.ReadFile(filepath.Join(out, "data/c", lang+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var courses map[string]staticCourse
		if err := json.Unmarshal(data, &courses); err != nil {
			t.Fatal(err)
		}
		for id, course := range courses {
			native := lang
			if len(course.Lessons) > 0 && strings.HasPrefix(course.Lessons[0][2], "/b/en/") {
				native = "en"
			}
			if native != lang && course.UI != "/b"+srv.asset("ui-"+native+".js") {
				t.Fatalf("%s/%s missing fallback dictionary", lang, id)
			}
			if course.Outline != "/b"+srv.asset("outline-"+native+"-"+id+".js") {
				t.Fatalf("%s/%s incorrect outline", lang, id)
			}
			for _, url := range []string{course.Outline, course.UI} {
				if url != "" {
					if _, err := os.Stat(filepath.Join(out, strings.TrimPrefix(url, "/b/"))); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	security, err := os.ReadFile(filepath.Join(out, ".well-known/security.txt"))
	if err != nil || !strings.Contains(string(security), "Policy: https://example.test/repo/blob/main/SECURITY.md") || strings.Contains(string(security), "Canonical:") {
		t.Errorf("incorrect security reporting metadata: %s (%v)", security, err)
	}
	sw, _ := os.ReadFile(filepath.Join(out, "sw.js"))
	if strings.Contains(string(sw), "__BASE__") {
		t.Error("sw.js still has the base placeholder")
	}
}

func TestStaticPalette(t *testing.T) {
	c := staticEnv(t).client()
	_, body := c.get("/en/exams/az-900/")
	if !strings.Contains(body, `data-course-root="/en/exams/"`) || strings.Contains(body, "data-pal-item") {
		t.Fatal("static page should reference the shared catalog")
	}
	_, script := c.get("/static/app.js")
	if !strings.Contains(script, `"ID":"az-900"`) || strings.Contains(script, "/*OCA_PALETTE*/") {
		t.Fatal("missing exported palette")
	}
	if !regexp.MustCompile(`"ID":"az-802"[^}]*"Aliases":"[^"]*HyperV`).MatchString(script) {
		t.Error("shared palette lacks the Windows Server aliases")
	}
	_, search := c.get("/en/search/")
	if !regexp.MustCompile(`data-aliases="[^"]*HyperV[^"]*"><a href="/en/exams/az-802/"`).MatchString(search) {
		t.Error("static search lacks the Windows Server aliases")
	}
}

// A saved course already includes its localized dictionary. Keep the script-only
// controls there, with the same versioned sprite as the page. Links and quiz
// answers must remain available when scripts are disabled.
func TestBrowserControlSharing(t *testing.T) {
	c := staticEnv(t).client()
	uiPath := regexp.MustCompile(`/static/[0-9a-f]{12}-ui-[a-z-]+\.js`)
	sprite := regexp.MustCompile(`/static/[0-9a-f]{12}-icons\.svg`)
	for _, lang := range i18n.Supported {
		root := "/" + lang + "/exams/az-900/"
		_, practice := c.get(root + "practice/")
		path := uiPath.FindString(practice)
		if !strings.HasSuffix(path, "-ui-"+lang+".js") || !strings.Contains(practice, `data-ui="practiceControls"`) ||
			strings.Contains(practice, "tpl-quizctl-") {
			t.Fatalf("%s practice controls are not shared", lang)
		}
		_, script := c.get(path)
		for _, key := range []string{"exam.sim_pass", "home.questions", "exam.minutes", "guide.ready", "guide.start", "guide.play", "guide.score"} {
			if !strings.Contains(script, "\""+key+"\":") {
				t.Errorf("%s missing learner guidance text %s", lang, key)
			}
		}
		_, args, ok := strings.Cut(script, "(document, window.ocaText, ")
		var parts map[string]string
		if !ok || json.Unmarshal([]byte(strings.TrimSuffix(args, ");\n")), &parts) != nil {
			t.Fatalf("%s missing compiled controls", lang)
		}
		for name, markers := range map[string][]string{
			"appearance":       {`data-theme-set="system"`, `data-theme-set="light"`, `data-theme-set="dark"`, "summit-streak"},
			"level":            {"data-xp", "/" + lang + "/progress/#achievements"},
			"focus":            {"data-study-focus"},
			"checkpoint":       {"data-check", "data-next", "data-qnav"},
			"practiceControls": {"tpl-quizctl-learn", "tpl-quizctl-exam", "tpl-studyaid", "data-flag"},
		} {
			for _, marker := range markers {
				if !strings.Contains(parts[name], marker) {
					t.Errorf("%s %s lacks %s", lang, name, marker)
				}
			}
		}
		if icon := sprite.FindString(practice); icon == "" || !strings.Contains(parts["checkpoint"], icon+"#check") {
			t.Errorf("%s inconsistent sprite version", lang)
		}
	}
	_, lesson := c.get("/en/exams/az-900/lessons/az900-l-1.2/")
	for _, marker := range []string{`data-ui="appearance"`, `data-ui="level"`, `data-ui="focus"`, `data-ui="checkpoint"`,
		`data-g="book"`, `data-reveal`, `class="why"`, `class="lsources"`, `href="/en/search/"`, `-icons.svg#search`} {
		if !strings.Contains(lesson, marker) {
			t.Errorf("missing %s", marker)
		}
	}
	for _, duplicate := range []string{`data-qctl`, `data-theme-set`, `data-study-focus`, `-icons.svg#book"`} {
		if strings.Contains(lesson, duplicate) {
			t.Errorf("repeated lesson markup %s", duplicate)
		}
	}
}
