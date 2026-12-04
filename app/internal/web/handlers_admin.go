package web

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/store"
)

// Admin pages. An admin is a listed email (OCA_ADMINS) with a confirmed
// address and two-step sign-in on. Anyone else gets a plain 404, so the pages
// do not show up in probing.

func (s *Server) isAdmin(u *store.User) bool {
	return u != nil && s.cfg.Admins[strings.ToLower(u.Email)] && u.EmailVerified && u.TOTPEnabled
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if s.isAdmin(u) {
			w.Header().Set("Cache-Control", "no-store")
			next(w, r)
			return
		}
		if u != nil && s.cfg.Admins[strings.ToLower(u.Email)] {
			// A listed admin who has not finished the requirements is told why.
			s.message(w, r, http.StatusForbidden, "admin.title", "admin.needs_2fa")
			return
		}
		s.notFound(w, r)
	}
}

// Resolution choices for a report. The stored value is the key; the page shows
// the translated label.
var resolutions = []string{"fixed", "not_an_error", "duplicate", "out_of_scope"}

type adminReport struct {
	store.Report
	Question *content.Question
	File     string // path inside the project, for the person fixing the item
}

func (s *Server) adminReports(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	open, err := s.st.OpenReports(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	done, err := s.st.RecentResolved(ctx, 20)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	var items []adminReport
	for _, rep := range open {
		lang := content.NormalizeLang(rep.Lang)
		if lang == "" {
			lang = "en"
		}
		it := adminReport{Report: rep, Question: s.lib.Question(rep.ItemID, lang)}
		if it.Question != nil {
			it.File = filepath.ToSlash(it.Question.Path) // already relative to the project root
		}
		items = append(items, it)
	}
	p := s.page(r, "admin.title")
	if r.URL.Query().Get("done") == "1" {
		p.Flash = p.T("admin.resolved")
	}
	p.D["open"] = items
	p.D["done"] = done
	p.D["resolutions"] = resolutions
	s.render(w, http.StatusOK, "admin_reports", p)
}

func (s *Server) adminResolve(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	kind := r.PostFormValue("resolution")
	valid := false
	for _, k := range resolutions {
		valid = valid || k == kind
	}
	if !valid {
		s.message(w, r, http.StatusBadRequest, "error.title", "error.not_found")
		return
	}
	note := strings.TrimSpace(r.PostFormValue("note"))
	if utf8.RuneCountInString(note) > 500 {
		note = string([]rune(note)[:500])
	}
	resolution := kind
	if note != "" {
		resolution += ": " + note
	}
	if err := s.st.ResolveReport(r.Context(), id, userFrom(r).ID, resolution); err != nil {
		if err == store.ErrNotFound {
			s.notFound(w, r)
			return
		}
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/"+langFrom(r)+"/admin/reports/?done=1", http.StatusSeeOther)
}
