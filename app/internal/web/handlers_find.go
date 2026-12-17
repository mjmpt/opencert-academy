package web

import (
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/i18n"
)

// courseInfo is the short text about a course shown on tiles and at the top of
// the course page.
type courseInfo struct {
	Level, Summary, Audience string
	// LevelBand groups the vendor level into one of three catalog filter
	// bands (beginner, intermediate, advanced) from the English level text,
	// so the filter behaves the same in every UI language.
	LevelBand string
	Intro     *content.Intro // nil when the course has no introduction file
	// Lang is the language Summary and Audience are written in. It differs
	// from the page language when the text falls back to English, so
	// templates can mark it with lang="en".
	Lang string
}

// courseInfo picks the text in this order: an introduction file written in the
// page language, the UI catalog strings for that language (older courses), the
// English introduction, then the English catalog strings.
func (s *Server) courseInfo(exam, lang string) courseInfo {
	in := s.lib.Intro(exam, lang)
	key := func(f string) string { return "course." + exam + "." + f }
	if in != nil && (in.Lang == lang || !i18n.Has(lang, key("summary"))) {
		info := courseInfo{Level: in.Level, Summary: in.Summary, Audience: in.Audience, Intro: in, Lang: in.Lang}
		if lang != "en" && in.Lang == "en" && i18n.Has(lang, key("level")) {
			info.Level = i18n.T(lang, key("level"))
		}
		info.LevelBand = s.levelBand(exam, info.Level, in)
		return info
	}
	textLang := "en"
	if i18n.Has(lang, key("summary")) {
		textLang = lang
	}
	out := courseInfo{Level: i18n.T(lang, key("level")), Summary: i18n.T(lang, key("summary")), Audience: i18n.T(lang, key("audience")), Intro: in, Lang: textLang}
	out.LevelBand = s.levelBand(exam, out.Level, in)
	return out
}

// levelBand maps a course level to a catalog filter band. The English level
// text decides, read from the English intro or catalog strings, so a course
// stays in the same band whatever language the page is in.
func (s *Server) levelBand(exam, level string, in *content.Intro) string {
	en := ""
	if in != nil && in.Lang == "en" {
		en = in.Level
	} else if ei := s.lib.Intro(exam, "en"); ei != nil {
		en = ei.Level
	}
	if en == "" {
		if s.lib.Exam(exam) != nil {
			en = i18n.T("en", "course."+exam+".level")
		}
	}
	if en == "" || strings.HasPrefix(en, "course.") {
		en = level
	}
	switch strings.ToLower(strings.TrimSpace(en)) {
	case "beginner", "fundamentals", "foundation", "entry":
		return "beginner"
	case "intermediate", "associate", "specialist":
		return "intermediate"
	case "advanced", "professional", "expert", "specialty":
		return "advanced"
	}
	return ""
}

// hasCourse reports whether an exam has lessons (registered exams without a
// written course stay out of the catalog, search and rankings).
func (s *Server) hasCourse(e *content.Exam) bool {
	return e.TargetForContent && len(s.lib.LessonsFor(e.ID, "en")) > 0
}

// ---- search ----

type searchHit struct {
	Exam *content.Exam
	Info courseInfo
}

// search answers /{lang}/search/?q=. It is public like the catalog, needs no
// JavaScript, and searches only the registry held in memory.
func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "search.title")
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) > 80 {
		q = string([]rune(q)[:80])
	}
	p.D["q"] = q
	if q != "" {
		var hits []searchHit
		for _, e := range s.lib.Search(q, s.hasCourse) {
			hits = append(hits, searchHit{e, s.courseInfo(e.ID, p.Lang)})
		}
		p.D["hits"] = hits
	}
	var all []searchHit
	for i := range s.lib.Registry.Exams {
		e := &s.lib.Registry.Exams[i]
		if s.hasCourse(e) {
			all = append(all, searchHit{e, s.courseInfo(e.ID, p.Lang)})
		}
	}
	p.D["all"] = all
	w.Header().Set("Referrer-Policy", "same-origin") // keep the query out of referrers to other sites
	s.render(w, http.StatusOK, "search", p)
}

// ---- most popular ----

// popularWindow is the rolling window for the ranking.
const popularWindow = 30 * 24 * time.Hour

// popularFallback orders courses while there is not enough usage data: the
// entry-level exams first, as a newcomer would look for them.
var popularFallback = []string{"az-900", "clf-c02", "secplus-v8", "ccna-v2", "gcp-cdl", "sc-900", "isc2-cc", "az-104", "saa-c03", "ai-901", "aif-c01", "gcp-ace", "cysa", "hpe6-a85", "jncia-junos"}

type popularCache struct {
	mu    sync.Mutex
	at    time.Time
	order []string
	live  bool // ranking based on real usage (else the fallback order)
}

// popular returns up to n exam IDs ranked by distinct learners in the last 30
// days, recomputed at most once an hour. Exams below the minimum learner count
// keep their fallback position after the ranked ones.
func (s *Server) popular(r *http.Request, n int) ([]string, bool) {
	c := &s.pop
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.order == nil || time.Since(c.at) > time.Hour {
		counts, err := s.st.Popularity(r.Context(), time.Now().Add(-popularWindow))
		if err != nil {
			s.log.Warn("popularity", "err", err)
			counts = nil
		}
		rank := map[string]int{}
		for i, id := range popularFallback {
			rank[id] = i
		}
		var ids []string
		for i := range s.lib.Registry.Exams {
			e := &s.lib.Registry.Exams[i]
			if s.hasCourse(e) {
				ids = append(ids, e.ID)
				if _, ok := rank[e.ID]; !ok {
					rank[e.ID] = len(popularFallback) + i
				}
			}
		}
		sort.SliceStable(ids, func(a, b int) bool {
			ca, cb := counts[ids[a]], counts[ids[b]]
			if ca != cb {
				return ca > cb
			}
			return rank[ids[a]] < rank[ids[b]]
		})
		c.order, c.at, c.live = ids, time.Now(), len(counts) > 0
	}
	out := c.order
	if len(out) > n {
		out = out[:n]
	}
	return out, c.live
}
