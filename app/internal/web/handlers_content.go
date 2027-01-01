package web

import (
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"

	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/sim"
)

type catalogEntry struct {
	Exam      *content.Exam
	Lessons   int
	Modules   int
	Minutes   int
	Questions int
	Langs     []string // languages the lessons are written in
	Info      courseInfo
	// Domains are the skill areas of the course's path certification
	// (data/paths.yaml), for the start-here area filter on the landing page.
	Domains []string
}

// vendorGroup is one vendor's courses in the landing-page catalog. Slug is the
// anchor the vendor rack in the masthead links to.
type vendorGroup struct {
	Name, Slug string
	Items      []catalogEntry
}

// slugify turns a vendor name into an ASCII anchor ("HPE Aruba Networking" ->
// "hpe-aruba-networking").
func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// home is the public landing page: what the platform is, how a course works,
// and the catalog. It stays open in private mode so visitors can read what
// OpenCert Academy is before they meet a sign-in form.
func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "")
	p.Title = i18n.T(p.Lang, "home.title")
	var cat []catalogEntry
	lessons, questions, native := 0, 0, 0
	for i := range s.lib.Registry.Exams {
		e := &s.lib.Registry.Exams[i]
		c := s.lib.Course(e.ID, p.Lang)
		if !e.TargetForContent || len(c.Lessons) == 0 {
			continue // registered exam whose course is not written yet: not listed
		}
		x := catalogEntry{Exam: e, Lessons: len(c.Lessons), Modules: c.ModuleCount(), Minutes: c.Minutes,
			Questions: len(s.lib.QuestionPool(e.ID, s.cfg.AllowDrafts)), Langs: s.lib.ActiveCourseLangs(e.ID),
			Info: s.courseInfo(e.ID, p.Lang)}
		if s.lib.Paths != nil {
			if pc := s.lib.Paths.ForExam(e.ID); pc != nil {
				x.Domains = pc.Domains
			}
		}
		if slices.Contains(x.Langs, p.Lang) {
			native++
		}
		lessons += x.Lessons
		questions += x.Questions
		cat = append(cat, x)
	}
	p.D["catalog"] = cat
	p.D["nativeCount"] = native
	// Most popular: the top six by distinct learners in the last 30 days.
	byID := map[string]catalogEntry{}
	for _, x := range cat {
		byID[x.Exam.ID] = x
	}
	ids, live := s.popular(r, 6)
	var top []catalogEntry
	for _, id := range ids {
		if x, ok := byID[id]; ok {
			top = append(top, x)
		}
	}
	p.D["popular"] = top
	p.D["popularLive"] = live
	p.D["examCount"] = len(cat)
	p.D["lessonCount"] = lessons
	p.D["questionCount"] = questions
	p.D["langCount"] = len(i18n.Supported)
	// The catalog grouped by vendor, vendors in order of first appearance. The
	// landing page names no single course as the place to start: visitors
	// explore the whole catalog.
	var groups []vendorGroup
	at := map[string]int{}
	for _, x := range cat {
		i, ok := at[x.Exam.Vendor]
		if !ok {
			i = len(groups)
			at[x.Exam.Vendor] = i
			groups = append(groups, vendorGroup{Name: x.Exam.Vendor, Slug: "v-" + slugify(x.Exam.Vendor)})
		}
		groups[i].Items = append(groups[i].Items, x)
	}
	p.D["groups"] = groups
	// Courses per skill area, for the start-here tiles. A course with two
	// areas counts in both, matching what the area filter shows.
	domainCounts := map[string]int{}
	for _, x := range cat {
		for _, d := range x.Domains {
			domainCounts[d]++
		}
	}
	p.D["domainCounts"] = domainCounts
	if u := p.User; u != nil {
		p.D["resume"] = s.resumeLesson(r, u.ID, p.Lang)
	}
	s.render(w, http.StatusOK, "home", p)
}

// resumeItem is the "pick up where you left off" link on the landing page.
type resumeItem struct {
	Exam   *content.Exam
	Lesson *content.Lesson
}

// resumeLesson finds the course the user marked a lesson in most recently and
// the next lesson there that is not done. It returns nil when there is none
// (no progress yet, or that course is finished); errors only lose the link.
func (s *Server) resumeLesson(r *http.Request, userID int64, lang string) *resumeItem {
	marks, err := s.st.AllProgress(r.Context(), userID)
	if err != nil {
		s.log.Warn("resume lesson", "err", err)
		return nil
	}
	if len(marks) == 0 {
		return nil
	}
	exam := marks[len(marks)-1].Exam // newest mark
	e := s.lib.Exam(exam)
	if e == nil {
		return nil
	}
	done := map[string]bool{}
	for _, m := range marks {
		if m.Exam == exam {
			done[m.Lesson] = true
		}
	}
	_, next := courseStats(s.lib.Course(exam, lang), done)
	if next == nil {
		return nil
	}
	return &resumeItem{Exam: e, Lesson: next}
}

func (s *Server) supportPage(w http.ResponseWriter, r *http.Request) {
	u := SupportURL(s.cfg.SupportURL)
	if u == "" {
		s.notFound(w, r)
		return
	}
	p := s.page(r, "donate.title")
	p.D["donateURL"] = u
	s.render(w, http.StatusOK, "support", p)
}

func (s *Server) textPage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.page(r, name+".title")
		if s.cfg.Local && (name == "privacy" || name == "terms") {
			p.Flash = i18n.T(p.Lang, "profiles.legal_note")
		}
		doc := name
		if s.cfg.Static && (name == "privacy" || name == "terms") {
			// The browser edition has its own privacy notice and terms of
			// use: no accounts, no consent record, files on GitHub Pages.
			doc = name + "-browser"
		}
		if doc, ok := s.legalDoc(doc, p.Lang); ok {
			p.D["doc"] = doc
			s.render(w, http.StatusOK, "legal", p)
			return
		}
		p.D["body"] = i18n.T(p.Lang, name+".body")
		s.render(w, http.StatusOK, "text", p)
	}
}

// progress loads the signed-in user's done marks for an exam (empty when
// signed out).
func (s *Server) progress(r *http.Request, exam string) (map[string]bool, error) {
	u := userFrom(r)
	if u == nil {
		return map[string]bool{}, nil
	}
	return s.st.LessonsDone(r.Context(), u.ID, exam)
}

// courseStats counts done lessons and picks the lesson to continue with: the
// first one in study order that is not done.
func courseStats(c *content.Course, done map[string]bool) (int, *content.Lesson) {
	n := 0
	var next *content.Lesson
	for _, l := range c.Lessons {
		if done[l.ID] {
			n++
		} else if next == nil {
			next = l
		}
	}
	return n, next
}

func (s *Server) examPage(w http.ResponseWriter, r *http.Request) {
	e := s.lib.Exam(r.PathValue("exam"))
	if e == nil {
		s.notFound(w, r)
		return
	}
	p := s.page(r, "")
	p.Title = e.Name
	c := s.lib.Course(e.ID, p.Lang)
	done, err := s.progress(r, e.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	n, next := courseStats(c, done)
	p.D["exam"] = e
	p.D["course"] = c
	p.D["courseLangs"] = s.lib.ActiveCourseLangs(e.ID)
	p.D["done"] = done
	p.D["doneCount"] = n
	p.D["continue"] = next
	pool := s.lib.QuestionPool(e.ID, s.cfg.AllowDrafts)
	p.D["pool"] = len(pool)
	size := e.SimQuestions()
	p.D["short"] = len(pool) > 0 && len(pool) < size
	p.D["drafts"] = s.cfg.AllowDrafts
	p.D["info"] = s.courseInfo(e.ID, p.Lang)
	lo, hi, pass, percent := e.Scale()
	p.D["sim"] = simFacts{Questions: size, Minutes: e.SimMinutes(), Min: lo, Max: hi, Pass: pass, Percent: percent,
		Target: sim.ScaleResult(e, 0, 0).Target, Estimated: e.Practice.Estimated, Note: e.Practice.Note}
	s.addPathNext(p, e.ID)
	if p.Static && p.D["pathCert"] != nil {
		// Preview a real project without downloading the question bank.
		projects, err := s.lib.ProjectSet(e.ID, "en", nil)
		lang := "en"
		if err == nil && p.Lang != "en" && slices.Contains(s.lib.CourseLangs(e.ID), p.Lang) {
			lang = p.Lang
			projects, err = s.lib.ProjectSet(e.ID, lang, projects)
		}
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		p.D["exampleProject"] = projects[0].Title
		p.D["exampleLang"] = lang
	}
	s.render(w, http.StatusOK, "exam", p)
}

// simFacts describes the practice exam on the course page.
type simFacts struct {
	Questions, Minutes, Min, Max, Pass, Target int
	Percent                                    bool
	Estimated                                  []string
	Note                                       string
}

// myCourse is one course on the "My courses" page.
type myCourse struct {
	Exam  *content.Exam
	Info  courseInfo
	Done  int
	Total int
	Next  *content.Lesson
}

// myCourses lists the courses a learner has started, with progress and the
// lesson to continue with, plus recent simulations.
func (s *Server) myCourses(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	p := s.page(r, "my.title")
	marks, err := s.st.AllProgress(r.Context(), u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	attempts, err := s.st.ListAttempts(r.Context(), u.ID, 10)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	order := []string{}
	done := map[string]map[string]bool{}
	note := func(exam string) {
		if done[exam] == nil {
			done[exam] = map[string]bool{}
			order = append(order, exam)
		}
	}
	for i := len(marks) - 1; i >= 0; i-- { // newest first
		note(marks[i].Exam)
		done[marks[i].Exam][marks[i].Lesson] = true
	}
	for _, a := range attempts {
		note(a.Exam)
	}
	var list []myCourse
	for _, id := range order {
		e := s.lib.Exam(id)
		if e == nil {
			continue
		}
		c := s.lib.Course(id, p.Lang)
		n, next := courseStats(c, done[id])
		list = append(list, myCourse{Exam: e, Info: s.courseInfo(id, p.Lang), Done: n, Total: len(c.Lessons), Next: next})
	}
	p.D["courses"] = list
	p.D["attempts"] = attempts
	names := map[string]string{}
	for _, a := range attempts {
		if e := s.lib.Exam(a.Exam); e != nil {
			names[a.Exam] = e.Name
		}
	}
	p.D["names"] = names
	s.render(w, http.StatusOK, "my", p)
}

// checkItem is one knowledge-check question shown under a lesson.
type checkItem struct {
	N       int
	Q       *content.Question
	Options []content.Option // Q.Options in random order
}

func (s *Server) lessonPage(w http.ResponseWriter, r *http.Request) {
	e := s.lib.Exam(r.PathValue("exam"))
	if e == nil {
		s.notFound(w, r)
		return
	}
	lang := langFrom(r)
	l := s.lib.Lesson(e.ID, r.PathValue("lesson"), lang)
	if l == nil || l.Status == "retired" {
		s.notFound(w, r)
		return
	}
	c := s.lib.Course(e.ID, lang)
	done, err := s.progress(r, e.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := s.page(r, "")
	p.Title = l.Title
	sec, mod := c.ModuleOf(l.ID)
	n, _ := courseStats(c, done)
	p.D["exam"] = e
	p.D["lesson"] = l
	if p.Static {
		p.D["lessonLangs"] = s.lib.ActiveCourseLangs(e.ID)
		p.D["lessonMenuLangs"] = s.lib.CourseLangs(e.ID)
	}
	p.D["course"] = c
	p.D["section"] = sec
	p.D["module"] = mod
	p.D["done"] = done
	p.D["doneCount"] = n
	p.D["pos"] = c.Index(l.ID) + 1
	p.D["prev"] = c.Prev(l.ID)
	p.D["next"] = c.Next(l.ID)
	p.D["fallback"] = l.Lang != lang
	// Checkpoint quiz: only on every third lesson of a section (and on the
	// section's last lesson). It covers the lessons of that block.
	covers, nextAt := c.Checkpoint(l.ID)
	checks := s.checkpointQuestions(c, covers, lang)
	if len(covers) == 0 {
		// Prefer a skill-level question. For lessons mapped to a whole
		// objective, include questions on its children. The stable order
		// keeps self-checks identical across offline and live exports.
		for _, oid := range l.ObjectiveIDs {
			pool := s.lib.QuestionsForObjective(e.ID, oid, s.cfg.AllowDrafts)
			if len(pool) == 0 {
				continue
			}
			slices.SortFunc(pool, func(a, b *content.Question) int { return strings.Compare(a.ID, b.ID) })
			pos := c.Index(l.ID)
			if pos < 0 {
				break
			}
			q := s.lib.Question(pool[pos%len(pool)].ID, lang)
			if q != nil {
				options := slices.Clone(q.Options)
				order := rand.New(rand.NewPCG(uint64(pos)+1, uint64(len(pool)))) // #nosec G404 -- presentation order only
				order.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })
				checks = []checkItem{{Q: q, Options: options, N: 1}}
				p.D["quick"] = true
				break
			}
		}
	}
	p.D["checks"] = checks
	p.D["covers"] = covers
	p.D["nextCheck"] = nextAt
	s.render(w, http.StatusOK, "lesson", p)
}

// checkpointQuestions picks pool questions for a checkpoint: for each covered
// lesson, questions on its module, those tagged with the lesson's own skills
// first, taken in turn from each lesson so every lesson gets asked about. A
// block of n lessons gets n+2 questions, at most 5. Each page view draws at
// random inside those rules and shows questions and options in random order,
// so a learner who comes back meets other questions or a new order.
func (s *Server) checkpointQuestions(c *content.Course, covers []*content.Lesson, lang string) []checkItem {
	shuffle := func(qs []*content.Question) {
		rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] }) // #nosec G404 -- presentation order only
	}
	if len(covers) == 0 {
		return nil
	}
	limit := len(covers) + 2
	if limit > 5 {
		limit = 5
	}
	var queues [][]*content.Question
	for _, l := range covers {
		_, mod := c.ModuleOf(l.ID)
		if mod == nil {
			continue
		}
		own := map[string]bool{}
		for _, id := range l.ObjectiveIDs {
			own[id] = true
		}
		var first, rest []*content.Question
		for _, q := range s.lib.QuestionsForObjective(c.Exam.ID, mod.ID, s.cfg.AllowDrafts) {
			mine := false
			for _, id := range q.ObjectiveIDs {
				mine = mine || own[id]
			}
			if mine {
				first = append(first, q)
			} else {
				rest = append(rest, q)
			}
		}
		shuffle(first)
		shuffle(rest)
		queues = append(queues, append(first, rest...))
	}
	seen := map[string]bool{}
	var out []checkItem
	for progress := true; progress && len(out) < limit; {
		progress = false
		for qi := range queues {
			for len(queues[qi]) > 0 && seen[queues[qi][0].ID] {
				queues[qi] = queues[qi][1:]
			}
			if len(queues[qi]) == 0 || len(out) == limit {
				continue
			}
			q := queues[qi][0]
			queues[qi] = queues[qi][1:]
			seen[q.ID] = true
			lq := s.lib.Question(q.ID, lang)
			if lq == nil {
				continue
			}
			opts := append([]content.Option(nil), lq.Options...)
			rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] }) // #nosec G404 -- presentation order only
			out = append(out, checkItem{Q: lq, Options: opts})
			progress = true
		}
	}
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] }) // #nosec G404 -- presentation order only
	for i := range out {
		out[i].N = i + 1
	}
	return out
}

// lessonDone marks a lesson done (or not done, with undo=1) and moves on: to
// the next lesson in study order, or back to the course page after the last.
func (s *Server) lessonDone(w http.ResponseWriter, r *http.Request) {
	e := s.lib.Exam(r.PathValue("exam"))
	lang := langFrom(r)
	if e == nil {
		s.notFound(w, r)
		return
	}
	c := s.lib.Course(e.ID, lang)
	id := r.PathValue("lesson")
	if c.Index(id) < 0 {
		s.notFound(w, r)
		return
	}
	u := userFrom(r)
	base := "/" + lang + "/exams/" + e.ID + "/"
	if r.PostFormValue("undo") == "1" {
		if err := s.st.UnmarkLesson(r.Context(), u.ID, e.ID, id); err != nil {
			s.serverError(w, r, err)
			return
		}
		http.Redirect(w, r, base+"lessons/"+id+"/", http.StatusSeeOther)
		return
	}
	if err := s.st.MarkLessonDone(r.Context(), u.ID, e.ID, id); err != nil {
		s.serverError(w, r, err)
		return
	}
	if next := c.Next(id); next != nil {
		http.Redirect(w, r, base+"lessons/"+next.ID+"/", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, base+"#done", http.StatusSeeOther)
}
