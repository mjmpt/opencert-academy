package web

// The browser edition. `oca static` renders every public page into plain
// files that any static host can serve (GitHub Pages, a USB stick, a folder
// on a laptop). Progress lives in the learner's browser: static.js keeps lesson
// marks and practice results in localStorage, asks the browser to keep that
// storage, offers a progress file to save and load, and warns when the browser
// may throw the data away. Practice exams are built and scored in the browser
// from per-exam question files, with the same rules as package sim.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/sim"
)

// staticCSP is the policy of the static pages. A static host cannot send
// headers, so it goes in a meta element; frame-ancestors is not allowed there.
const staticCSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self'; object-src 'none'; form-action 'self'; base-uri 'none'"

// SetLang is the link that shows the current page in language l.
func (p *Page) SetLang(l string) string {
	if p.Static {
		return "/" + l + p.Path
	}
	return "/setlang?to=" + qesc(l) + "&next=" + qesc(p.Path)
}

// qesc escapes a query value the way html/template does inside an href
// (lowercase hex), so the hosted site keeps its exact links.
func qesc(s string) string {
	e := url.QueryEscape(s)
	b := []byte(e)
	for i := 0; i+2 < len(b); i++ {
		if b[i] == '%' {
			b[i+1] = lowerHex(b[i+1])
			b[i+2] = lowerHex(b[i+2])
		}
	}
	return string(b)
}

func lowerHex(c byte) byte {
	if c >= 'A' && c <= 'F' {
		return c + 'a' - 'A'
	}
	return c
}

// SetTheme is the link that picks theme t. The static site has no server to
// remember it: static.js stores the choice in the browser.
func (p *Page) SetTheme(t string) string {
	if p.Static {
		return "#theme-" + t
	}
	return "/settheme?to=" + qesc(t) + "&next=" + qesc(p.L(p.Path))
}

// PathsHref links to the certification path map for one role or one vendor.
// The static site has one page per role and per vendor instead of a query.
func (p *Page) PathsHref(role, vendor string) string {
	switch {
	case p.Static && role != "":
		return p.L("/paths/role-" + role + "/")
	case p.Static && vendor != "":
		return p.L("/paths/vendor-" + slugify(vendor) + "/")
	case role != "":
		return p.L("/paths/") + "?role=" + url.QueryEscape(role)
	case vendor != "":
		return p.L("/paths/") + "?vendor=" + url.QueryEscape(vendor)
	}
	return p.L("/paths/")
}

// JSONT returns the translations of keys (and of their "_one" variants where
// the catalog has them) as a JSON object, for static.js. Values keep their
// %d and %s placeholders.
func (p *Page) JSONT(keys ...string) string {
	m := map[string]string{}
	for _, k := range keys {
		m[k] = i18n.T(p.Lang, k)
		if i18n.Has(p.Lang, k+"_one") {
			m[k+"_one"] = i18n.T(p.Lang, k+"_one")
		}
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// StaticCSP is the meta Content-Security-Policy of the static pages.
func (p *Page) StaticCSP() string { return staticCSP }

// staticKeys are the shared labels in each browser dictionary.
var staticKeys = []string{
	"guide.play", "guide.pause", "guide.replay", "guide.expand", "guide.text", "guide.speed",
	"quiz.prev", "quiz.next", "support.close", "course.total_min", "guide.ready", "guide.start",
	"home.questions", "exam.sim_pass", "sim.mode_exam_p", "guide.rules", "guide.score", "exam.minutes",
	"summit.dashboard", "summit.welcome", "summit.start", "summit.activity",
	"summit.tests", "summit.labs", "summit.bookmarks", "summit.bookmark", "summit.unmark",
	"summit.notes", "summit.achievements", "summit.streak", "summit.empty", "summit.points",
	"summit.tools", "summit.insights", "summit.help", "summit.focus",
	"home.level_label", "prefs.save", "prefs.saved", "nav.my", "nav.catalog", "nav.paths", "static.progress",
	"nav.exams", "quality.title", "quality.checked", "quality.review", "quality.last",
	"quality.reviewNote", "quality.match", "quality.languages", "quality.official",
	"quality.unknown", "quality.retire", "quality.lesson", "quality.question",
	"quality.lab", "quality.gap", "quality.note", "quality.name",
	"quality.version", "quality.coverage", "quality.fresh", "quality.stale",
	"quality.empty", "road.title", "road.intro", "road.role",
	"road.stage", "road.recommend", "road.why", "road.choice",
	"road.compare", "road.compareWith", "road.shared", "road.overlap",
	"road.none", "road.skills", "road.work", "road.progress",
	"road.prereq", "road.vendor", "road.saved", "road.save",
	"road.current", "road.complete", "road.start", "road.track",
	"road.level", "road.course", "road.cloud-admin", "road.cloud-architect",
	"road.network-admin", "road.network-engineer", "road.security-analyst", "road.security-engineer",
	"road.security-architect", "road.linux-admin", "road.systems-admin", "road.virtualization",
	"road.devops", "road.platform", "road.developer", "road.data-analyst",
	"road.data-engineer", "road.ai-engineer", "road.service-manager", "road.project-manager",
	"skill.cloud", "skill.network", "skill.security", "skill.identity",
	"skill.storage", "skill.governance", "skill.architecture", "skill.operations",
	"skill.automation", "skill.linux", "skill.windows", "skill.software",
	"skill.data", "skill.ai", "skill.monitoring", "skill.delivery",
	"skill.leadership", "skill.service", "skill.virtualization", "skill.containers",
	"skill.testing", "work.title", "work.intro", "work.incident",
	"work.challenge", "work.capstone", "work.check", "work.reset",
	"work.hint", "work.more", "work.solution", "work.retry",
	"work.fixed", "work.success", "work.start", "work.progress",
	"work.evidence", "work.coached", "work.initial", "work.setting",
	"work.next", "work.continue", "work.saved", "work.hints",
	"work.try", "work.go",
	"dash.title", "dash.choose", "dash.today", "dash.prep",
	"dash.formula", "dash.lessons", "dash.labs", "dash.confident",
	"dash.remaining", "dash.plan", "dash.date", "dash.minutes",
	"dash.days", "dash.save", "dash.saved", "dash.failed",
	"dash.week", "dash.left", "dash.past", "dash.pace",
	"dash.short", "dash.resume", "dash.read", "dash.lab",
	"dash.review", "dash.gap", "dash.trend", "dash.trend_p",
	"dash.none", "dash.topics", "dash.topic_p", "dash.missed",
	"dash.unsure", "dash.activities", "dash.done", "dash.todo",
	"dash.unavailable", "dash.all", "dash.budget", "dash.split",
	"dash.no_data", "dash.review_p", "dash.start",
	"adapt.title", "adapt.intro", "adapt.smart", "adapt.smart_p",
	"adapt.diagnostic", "adapt.diagnostic_p", "adapt.weak", "adapt.due",
	"adapt.mistakes", "adapt.unseen", "adapt.custom", "adapt.questions",
	"adapt.domain", "adapt.objective", "adapt.all", "adapt.start",
	"adapt.empty", "adapt.unsure", "adapt.lesson", "adapt.next",
	"adapt.now", "adapt.schedule", "adapt.seen", "adapt.retained",
	"adapt.progress", "adapt.available", "adapt.note", "adapt.again",
	"adapt.saved", "adapt.reveal", "adapt.session",
	"static.remind_h", "static.remind_p", "static.save", "static.later", "static.saved",
	"static.nostore_h", "static.nostore_p", "static.risk_h", "static.risk_p", "static.progress",
	"static.offline_save", "static.offline_busy", "static.offline_done", "static.offline_fail",
	"course.done_of", "course.continue", "course.start", "course.continue_with", "course.start_with",
	"course.all_done", "course.all_done_p", "search.none", "theme.label",
	"course.week_label", "course.week_goal", "home.card_pct",
	"lesson.kc_title", "course.min", "lesson.finish_h", "lesson.finish_p", "lesson.finish_last",
	"lesson.complete_next", "lesson.complete", "lesson.completed", "lesson.done_p", "lesson.next", "lesson.undo",
	"palette.label", "palette.placeholder", "palette.empty", "palette.move", "palette.open", "palette.anywhere",
}

// practiceKeys are the strings the practice page needs to build a simulation
// and its result in the browser.
var practiceKeys = []string{
	"sim.mode_learn", "sim.mode_exam", "sim.title", "sim.learn_title", "sim.learn_p", "sim.ends",
	"sim.time_left", "sim.question", "sim.pick_many", "sim.pick_one", "sim.show_answer", "sim.answer_is",
	"quiz.fill_hint", "quiz.fill_label",
	"sim.confirm", "sim.submit", "sim.learn_submit", "sim.start_exam", "sim.start_learn",
	"result.title", "result.right", "result.wrong", "result.scale_pct", "result.scale", "result.pass",
	"result.fail", "result.pass_mark_pct", "result.pass_mark", "result.estimate", "result.score",
	"result.wrong_n", "result.target", "result.target_pct", "result.target_met", "result.target_why",
	"result.note", "result.scale_note", "result.by_domain", "result.review", "result.only_wrong",
	"result.show_all", "result.your_answer", "result.none", "result.why_wrong", "result.late",
	"report.summary", "static.report_p", "static.report_go", "static.loading", "static.load_fail",
	"static.no_attempt", "exam.empty_pool",
}

// ---- static-only handlers ----

// pathsStatic serves /{lang}/paths/role-<id>/ and /{lang}/paths/vendor-<slug>/,
// the static stand-ins for /paths/?role= and /paths/?vendor=.
func (s *Server) pathsStatic(w http.ResponseWriter, r *http.Request) {
	sel := r.PathValue("sel")
	q := url.Values{}
	switch {
	case strings.HasPrefix(sel, "role-") && s.lib.Paths != nil && s.lib.Paths.Role(strings.TrimPrefix(sel, "role-")) != nil:
		q.Set("role", strings.TrimPrefix(sel, "role-"))
	case strings.HasPrefix(sel, "vendor-") && s.lib.Paths != nil:
		for _, v := range s.lib.Paths.Vendors() {
			if "vendor-"+slugify(v) == sel {
				q.Set("vendor", v)
			}
		}
	}
	if len(q) == 0 {
		s.notFound(w, r)
		return
	}
	r2 := r.Clone(r.Context())
	r2.URL.RawQuery = q.Encode()
	s.paths(w, r2)
}

// myStatic is "My courses" on the static site: an empty frame that static.js
// fills from the progress kept in the browser.
func (s *Server) myStatic(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "dash.title")
	s.render(w, http.StatusOK, "my", p)
}

// progressStatic is the page where a learner saves, loads and clears the
// progress kept in this browser.
func (s *Server) progressStatic(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "static.progress")
	s.render(w, http.StatusOK, "progress", p)
}

// practiceStatic is the frame of a practice exam on the static site.
// static.js reads the mode from the query, builds the question set from the
// exam's question file and shows the simulation and later its result.
func (s *Server) practiceStatic(w http.ResponseWriter, r *http.Request) {
	e := s.lib.Exam(r.PathValue("exam"))
	if e == nil || len(s.lib.QuestionPool(e.ID, s.cfg.AllowDrafts)) == 0 {
		s.notFound(w, r)
		return
	}
	p := s.page(r, "")
	p.Title = e.Name + " · " + i18n.T(p.Lang, "exam.practice")
	qlang := "en"
	for _, l := range s.lib.CourseLangs(e.ID) {
		if l == p.Lang {
			qlang = l
		}
	}
	p.D["exam"] = e
	p.D["qlang"] = qlang
	s.render(w, http.StatusOK, "practice", p)
}

// ---- export ----

// ExportResult says what Export wrote.
type ExportResult struct {
	Pages, Files int
	Bytes        int64
	Missing      []string // internal links with no file behind them (should be empty)
}

// staticQuestion is one practice question in a question file. The answer key
// and objectives come from the English item, the text from the translation.
type staticQuestion struct {
	ID        string            `json:"id"`
	Domain    string            `json:"d"`
	Obj       string            `json:"o"`
	OIDs      []string          `json:"oids"`
	Multi     bool              `json:"m,omitempty"`
	Fill      bool              `json:"f,omitempty"`
	FoldCase  bool              `json:"fc,omitempty"`
	Accept    []string          `json:"acc,omitempty"`
	Lang      string            `json:"lang"`
	Scenario  string            `json:"s,omitempty"`
	Question  string            `json:"q"`
	Options   [][2]string       `json:"opts"`
	Answer    []string          `json:"a"`
	Withdrawn bool              `json:"w,omitempty"`
	Correct   string            `json:"ec"`
	Wrong     map[string]string `json:"ew,omitempty"`
	Sources   [][2]string       `json:"src,omitempty"`
}

type staticDomain struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Weight float64 `json:"w"`
}

// staticExam is the head of a question file: what sim.Build and
// sim.ScaleResult need to know about the exam.
type staticExam struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Size    int            `json:"size"`
	Minutes int            `json:"minutes"`
	Domains []staticDomain `json:"domains"`
	Min     int            `json:"min"`
	Max     int            `json:"max"`
	Pass    int            `json:"pass"`
	Target  int            `json:"target"`
	Percent bool           `json:"pct"`
	PassEst bool           `json:"passEst"`
}

type staticQuestionFile struct {
	Projects  []content.Project      `json:"projects,omitempty"`
	Quality   content.Quality        `json:"quality"`
	Exam      staticExam             `json:"exam"`
	Lessons   map[string][2]string   `json:"lessons"`
	Study     map[string]staticStudy `json:"study"`
	Questions []staticQuestion       `json:"questions"`
	Saved     []staticQuestion       `json:"saved,omitempty"`
}

type staticStudy struct {
	Min        int         `json:"min"`
	Labs       [][2]string `json:"labs,omitempty"`
	Objectives []string    `json:"objectives"`
}

// Keep study metadata in the course's offline question file. Only the
// selected course needs to load all of its lesson and question details.
func courseStudy(lib *content.Library, exam, lang string) map[string]staticStudy {
	out := map[string]staticStudy{}
	for _, lesson := range lib.Course(exam, lang).Lessons {
		study := staticStudy{Min: lesson.Minutes}
		for _, lab := range lesson.Labs {
			study.Labs = append(study.Labs, [2]string{lab.ID, lab.Title})
		}
		seen := map[string]bool{}
		for _, id := range lesson.ObjectiveIDs {
			parent := lib.ObjectiveOf(id)
			if parent == "" {
				parent = id
			}
			if !seen[parent] {
				study.Objectives = append(study.Objectives, parent)
				seen[parent] = true
			}
		}
		out[lesson.ID] = study
	}
	return out
}

// objectiveLessonLinks returns the first exported lesson for each objective
// represented in the course language. LessonsFor supplies English where a
// translation is missing, so the link language always matches the lesson.
func objectiveLessonLinks(lib *content.Library, exam, lang, base string) map[string][2]string {
	links := map[string][2]string{}
	for _, lesson := range lib.Course(exam, lang).Lessons {
		for _, id := range lesson.ObjectiveIDs {
			objective := lib.ObjectiveOf(id)
			if objective == "" {
				objective = id
			}
			// Prefer a skill-level match for feedback, keeping the module fallback.
			for _, key := range []string{id, objective} {
				if _, exists := links[key]; !exists {
					links[key] = [2]string{lesson.Title, base + "/" + lesson.Lang + "/exams/" + exam + "/lessons/" + lesson.ID + "/"}
				}
			}
		}
	}
	return links
}

type coverageSummary struct {
	Checked    string `json:"checked"`
	Objectives int    `json:"objectives"`
	Covered    int    `json:"covered"`
	Questions  int    `json:"questions"`
	Projects   int    `json:"projects"`
}

// staticCourse is one course in a course index (data/c/<lang>.json): what
// static.js needs for "My courses", the resume link and offline saving.
type staticCourse struct {
	Code     string          `json:"code,omitempty"`
	Scene    string          `json:"scene"`
	Art      string          `json:"art"`
	Coverage coverageSummary `json:"coverage"`
	Minutes  int             `json:"minutes"`
	Labs     []string        `json:"labs,omitempty"`
	Name     string          `json:"n"`
	Vendor   string          `json:"v"`
	Level    string          `json:"lv"`
	Href     string          `json:"h"`
	Lessons  [][3]string     `json:"l"` // id, title, page
	Langs    []string        `json:"langs"`
	Outline  string          `json:"outline,omitempty"`
	UI       string          `json:"ui,omitempty"`
	QSrc     string          `json:"q,omitempty"` // question file
	Assets   []string        `json:"assets,omitempty"`
}

var (
	linkAttr = regexp.MustCompile(`(\s(?:href|src|action|data-href|data-src|data-icons)=")(/[^"]*)"`)
	lessonRe = regexp.MustCompile(`^/([a-z-]+)/exams/([^/]+)/lessons/(.*)$`)
	cssURL   = regexp.MustCompile(`url\("/`)
)

// Export renders the whole site into out for a host that serves it under base
// ("" for the root of a domain, "/opencert-academy" for a GitHub project
// page). Lesson pages exist only in the languages a course is written in;
// links to a lesson in any other language lead to the English page.
func (s *Server) Export(out, base string, logf func(string, ...any)) (ExportResult, error) {
	var res ExportResult
	if !s.cfg.Static {
		return res, errors.New("export needs a server built with Config.Static")
	}
	base = strings.TrimSuffix(base, "/")
	if err := os.MkdirAll(out, 0o750); err != nil {
		return res, err
	}
	h := s.Handler()

	// native[lang][exam]: the course is written in lang.
	native := map[string]map[string]bool{}
	for _, e := range s.lib.Registry.Exams {
		for _, l := range s.lib.CourseLangs(e.ID) {
			if native[l] == nil {
				native[l] = map[string]bool{}
			}
			native[l][e.ID] = true
		}
	}
	lessonPage := func(p string) string {
		m := lessonRe.FindStringSubmatch(p)
		if m == nil || native[m[1]][m[2]] {
			return p
		}
		return "/en/exams/" + m[2] + "/lessons/" + m[3]
	}
	links := map[string]bool{}
	fix := func(b []byte) []byte {
		return linkAttr.ReplaceAllFunc(b, func(m []byte) []byte {
			sm := linkAttr.FindSubmatch(m)
			v := string(sm[2])
			if strings.HasPrefix(v, "//") {
				return m
			}
			v = lessonPage(v)
			links[v] = true
			return []byte(string(sm[1]) + base + v + `"`)
		})
	}
	write := func(rel string, b []byte) error {
		full := filepath.Join(out, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			return err
		}
		res.Files++
		res.Bytes += int64(len(b))
		return os.WriteFile(full, b, 0o600)
	}
	writeJSON := func(rel string, v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return write(rel, b)
	}
	render := func(p string, want int) ([]byte, error) {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			return nil, fmt.Errorf("%s: status %d", p, rec.Code)
		}
		return fix(rec.Body.Bytes()), nil
	}
	page := func(p string) error {
		b, err := render(p, http.StatusOK)
		if err != nil {
			return err
		}
		res.Pages++
		return write(strings.TrimPrefix(p, "/")+"index.html", b)
	}

	if s.lib.Paths != nil {
		roads, err := s.lib.Roadmaps()
		if err != nil {
			return res, err
		}
		if err := writeJSON("data/roadmaps.json", roads); err != nil {
			return res, err
		}
	}
	// Pages, language by language.
	for _, l := range i18n.Supported {
		list := []string{"/", "/about/", "/privacy/", "/terms/", "/search/", "/paths/", "/my/", "/progress/"}
		if s.cfg.SupportURL != "" {
			list = append(list, "/support/")
		}
		if ps := s.lib.Paths; ps != nil {
			for _, r := range ps.Roles {
				list = append(list, "/paths/role-"+r.ID+"/")
			}
			for _, v := range ps.Vendors() {
				list = append(list, "/paths/vendor-"+slugify(v)+"/")
			}
		}
		for _, e := range s.lib.Registry.Exams {
			list = append(list, "/exams/"+e.ID+"/")
			if len(s.lib.QuestionPool(e.ID, s.cfg.AllowDrafts)) > 0 {
				list = append(list, "/exams/"+e.ID+"/practice/")
			}
			if native[l][e.ID] {
				for _, ls := range s.lib.Course(e.ID, l).Lessons {
					list = append(list, "/exams/"+e.ID+"/lessons/"+ls.ID+"/")
				}
			}
		}
		for _, p := range list {
			if err := page("/" + l + p); err != nil {
				return res, err
			}
		}
		if logf != nil {
			logf("pages", "lang", l, "total", res.Pages)
		}
	}

	// The page for unknown addresses. GitHub Pages serves 404.html.
	nf := httptest.NewRecorder()
	// Render the normal error template directly. An unmatched ServeMux route
	// would export a plain text response without the site layout or CSP.
	s.notFound(nf, httptest.NewRequest(http.MethodGet, "/en/", nil))
	if nf.Code != http.StatusNotFound {
		return res, fmt.Errorf("render 404 page: status %d", nf.Code)
	}
	if err := write("404.html", fix(nf.Body.Bytes())); err != nil {
		return res, err
	}

	// RFC 9116 security.txt, so the reporting address in SECURITY.md is
	// also reachable at the well-known location.
	if s.cfg.Repo != "" {
		body := "Contact: " + s.cfg.Repo + "/security/advisories/new\n" +
			"Expires: " + time.Now().UTC().AddDate(0, 11, 0).Format(time.RFC3339) + "\n" +
			"Preferred-Languages: en\n" +
			"Policy: " + s.cfg.Repo + "/blob/main/SECURITY.md\n"
		if err := write(".well-known/security.txt", []byte(body)); err != nil {
			return res, err
		}
	}

	// Reuse each native report for the catalog. A fallback route points to
	// exactly the same edition as its question file.
	summaries := map[string]coverageSummary{}
	// Question files: one per exam and course language.
	for i := range s.lib.Registry.Exams {
		e := &s.lib.Registry.Exams[i]
		pool := s.lib.QuestionPool(e.ID, s.cfg.AllowDrafts)
		if len(pool) == 0 {
			continue
		}
		sc := sim.ScaleResult(e, 0, 0)
		head := staticExam{ID: e.ID, Name: e.Name, Size: e.SimQuestions(), Minutes: e.SimMinutes(),
			Min: sc.Min, Max: sc.Max, Pass: sc.Pass, Target: sc.Target, Percent: sc.Percent, PassEst: sc.PassEst}
		langs := s.lib.CourseLangs(e.ID)
		if !native["en"][e.ID] {
			langs = append(langs, "en")
		}
		var original []content.Project
		for _, l := range langs {
			f := staticQuestionFile{Exam: head, Quality: content.CourseQuality(s.lib, e.ID, l), Lessons: objectiveLessonLinks(s.lib, e.ID, l, base), Study: courseStudy(s.lib, e.ID, l)}
			if s.lib.Paths != nil && s.lib.Paths.ForExam(e.ID) != nil {
				projects, err := s.lib.ProjectSet(e.ID, l, original)
				if err != nil {
					return res, err
				}
				if l == "en" {
					original = projects
				}
				f.Projects = projects
				f.Quality.MapProjects(s.lib, l, projects)
			}
			for _, d := range e.Domains {
				f.Exam.Domains = append(f.Exam.Domains, staticDomain{ID: d.ID, Name: s.lib.DomainName(e.ID, l, d.ID, d.Name), Weight: d.WeightValue()})
			}
			// Keep the replay index separate from the practice bank and its counts.
			for _, q := range append(pool, s.lib.SavedQuestions(e.ID)...) {
				lq := s.lib.Question(q.ID, l)
				if lq == nil {
					continue
				}
				sq := staticQuestion{ID: q.ID, OIDs: q.ObjectiveIDs, Multi: q.Multi(), Fill: q.Fill(), FoldCase: q.FoldCase, Accept: q.Accept, Lang: lq.Lang,
					Scenario: lq.Scenario, Question: lq.Question, Answer: q.Answer, Withdrawn: q.Withdrawn,
					Correct: lq.Explanation.Correct, Wrong: lq.Explanation.Wrong}
				if len(q.ObjectiveIDs) > 0 {
					sq.Domain = s.lib.DomainOf(q.ObjectiveIDs[0])
					sq.Obj = s.lib.ObjectiveOf(q.ObjectiveIDs[0])
					if sq.Obj == "" {
						sq.Obj = q.ObjectiveIDs[0]
					}
				}
				for _, o := range lq.Options {
					sq.Options = append(sq.Options, [2]string{o.ID, o.Text})
				}
				for _, src := range lq.Sources {
					sq.Sources = append(sq.Sources, [2]string{src.Title, src.URL})
				}
				if q.SavedAttemptsOnly {
					if lq.Status == "published" {
						f.Saved = append(f.Saved, sq)
					}
				} else {
					f.Questions = append(f.Questions, sq)
				}
			}
			rel := "data/q/" + l + "/" + e.ID + ".json"
			summary := coverageSummary{Checked: f.Quality.Checked, Objectives: len(f.Quality.Objectives), Questions: f.Quality.Questions, Projects: len(f.Projects)}
			for _, o := range f.Quality.Objectives {
				if o.Lessons > 0 && o.Questions > 0 {
					summary.Covered++
				}
			}
			summaries[base+"/"+rel] = summary
			links["/"+rel] = true
			if err := writeJSON(rel, f); err != nil {
				return res, err
			}
		}
	}

	// Course indexes: one per interface language.
	for _, l := range i18n.Supported {
		idx := map[string]staticCourse{}
		for i := range s.lib.Registry.Exams {
			e := &s.lib.Registry.Exams[i]
			c := s.lib.Course(e.ID, l)
			if c == nil || len(c.Lessons) == 0 {
				continue
			}
			info := s.courseInfo(e.ID, l)
			sc := staticCourse{Scene: s.scene(e.ID), Art: base + s.cover(e.ID), Minutes: c.Minutes, Name: e.Name, Vendor: e.Vendor, Level: info.Level, Href: base + "/" + l + "/exams/" + e.ID + "/",
				Langs: s.lib.ActiveCourseLangs(e.ID)}
			if Known(e.Code) {
				sc.Code = e.Code.String()
			}
			// Offline courses include the landing page, paths and dashboard.
			for _, asset := range []string{"discovery.css", "discovery.js", "dashboard.css", "dashboard.js"} {
				sc.Assets = append(sc.Assets, base+s.asset(asset))
			}
			hasInteractive := false
			for _, ls := range c.Lessons {
				sc.Lessons = append(sc.Lessons, [3]string{ls.ID, ls.Title, base + lessonPage("/"+l+"/exams/"+e.ID+"/lessons/"+ls.ID+"/")})
				for _, lab := range ls.Labs {
					sc.Labs = append(sc.Labs, lab.ID)
				}
				if ls.HasInteractive {
					hasInteractive = true
				}
			}
			if hasInteractive {
				sc.Assets = append(sc.Assets, base+s.asset("learn.js"))
			}
			for _, a := range s.lib.CourseAssets(e.ID) {
				sc.Assets = append(sc.Assets, base+"/static/course/"+a.Exam+"/"+a.Name)
			}
			if len(s.lib.QuestionPool(e.ID, s.cfg.AllowDrafts)) > 0 {
				ql := "en"
				if native[l][e.ID] {
					ql = l
				}
				sc.QSrc = base + "/data/q/" + ql + "/" + e.ID + ".json"
				sc.Coverage = summaries[sc.QSrc]
			}
			nativeLang := l
			if !native[l][e.ID] {
				nativeLang = "en"
			}
			sc.Outline = base + s.asset("outline-"+nativeLang+"-"+e.ID+".js")
			if nativeLang != l {
				sc.UI = base + s.asset("ui-"+nativeLang+".js")
			}
			idx[e.ID] = sc
		}
		if err := writeJSON("data/c/"+l+".json", idx); err != nil {
			return res, err
		}
	}

	for name, b := range s.shared {
		if err := write("static/"+s.assetFile(name), b); err != nil {
			return res, err
		}
	}
	for _, a := range s.lib.Assets {
		if err := write("static/course/"+a.Exam+"/"+a.Name, a.Data); err != nil {
			return res, err
		}
	}
	// Static assets. The stylesheet's font URLs carry the base path.
	err := fs.WalkDir(staticFS, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := s.assetBytes(p)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(p, "static/")
		if path.Ext(name) == ".css" {
			b = cssURL.ReplaceAll(b, []byte(`url("`+base+`/`))
		}
		if name == "sw.js" {
			// The service worker must sit at the top of the site to look after
			// every page.
			return write("sw.js", bytes.ReplaceAll(b, []byte("__BASE__"), []byte(base)))
		}
		// Previously exported pages reference these stable URLs with a
		// version query. Keep them available for older cached HTML.
		if name == "style.css" || name == "app.js" || name == "boot.js" {
			if err := write("static/"+name, b); err != nil {
				return err
			}
		}
		return write("static/"+s.assetFile(name), b)
	})
	if err != nil {
		return res, err
	}
	if err := write("manifest.webmanifest", s.manifest(base)); err != nil {
		return res, err
	}
	if err := write("index.html", s.rootPage(base)); err != nil {
		return res, err
	}
	// No Jekyll processing on GitHub Pages: serve the files as they are.
	if err := write(".nojekyll", nil); err != nil {
		return res, err
	}

	// Every internal link must lead to a file.
	for l := range links {
		p := strings.SplitN(strings.SplitN(l, "#", 2)[0], "?", 2)[0]
		f := filepath.Join(out, filepath.FromSlash(strings.TrimPrefix(p, "/")))
		if strings.HasSuffix(p, "/") {
			f = filepath.Join(f, "index.html")
		}
		if _, err := os.Stat(f); err != nil {
			res.Missing = append(res.Missing, l)
		}
	}
	sort.Strings(res.Missing)
	return res, nil
}

// manifest is the web app manifest that makes the site installable.
func (s *Server) manifest(base string) []byte {
	m := map[string]any{
		"name":             "OpenCert Academy",
		"short_name":       "OpenCert",
		"description":      i18n.T("en", "site.tagline"),
		"start_url":        base + "/",
		"scope":            base + "/",
		"display":          "standalone",
		"background_color": "#10151d",
		"theme_color":      "#10151d",
		"icons": []map[string]string{
			{"src": base + "/static/icon.svg", "sizes": "any", "type": "image/svg+xml"},
			{"src": base + "/static/icon-192.png", "sizes": "192x192", "type": "image/png"},
			{"src": base + "/static/icon-512.png", "sizes": "512x512", "type": "image/png", "purpose": "any maskable"},
		},
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	return b
}

// rootPage is the site's front door. static.js sends the visitor on to the
// language they used last or the browser's preferred one; the list of
// languages works without it.
func (s *Server) rootPage(base string) []byte {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en" dir="ltr" data-base="` + base + `"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1">` +
		`<meta http-equiv="Content-Security-Policy" content="` + staticCSP + `">` +
		`<title>OpenCert Academy</title><link rel="manifest" href="` + base + `/manifest.webmanifest">` +
		`<link rel="icon" href="` + base + `/static/icon.svg" type="image/svg+xml">` +
		`<link rel="stylesheet" href="` + base + s.asset("style.css") + `">` +
		`<script src="` + base + s.asset("boot.js") + `"></script>` +
		`<script src="` + base + s.asset("static.js") + `" defer></script></head>` +
		`<body data-root-langs><main class="wrap page"><h1>OpenCert Academy</h1><ul class="langpick">`)
	for _, l := range i18n.Supported {
		fmt.Fprintf(&b, `<li><a href="%s/%s/" lang="%s" dir="%s" data-lang="%s">%s</a></li>`, base, l, i18n.HTMLLang(l), i18n.Dir(l), l, i18n.Name(l))
	}
	b.WriteString(`</ul></main><footer class="wrap"><p class="disclaimer">`)
	b.WriteString(html.EscapeString(i18n.T("en", "footer.disclaimer")))
	b.WriteString(`</p></footer></body></html>`)
	return []byte(b.String())
}
