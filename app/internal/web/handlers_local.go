package web

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/store"
)

// Profiles of the offline desktop app (Config.Local). Choosing a profile
// starts an ordinary session for that profile's users row, so the rest of the
// site does not need to know whether it runs online or on a desktop.

// toProfiles sends the sign-in and sign-up addresses to the profile list,
// keeping the page to return to.
func (s *Server) toProfiles(w http.ResponseWriter, r *http.Request) {
	to := "/" + langFrom(r) + "/profiles/"
	if next := localPath(r.URL.Query().Get("next")); next != "/" {
		to += "?next=" + url.QueryEscape(next)
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func (s *Server) profilesPage(w http.ResponseWriter, r *http.Request) {
	s.profilesRender(w, r, http.StatusOK, "", localPath(r.URL.Query().Get("next")))
}

func (s *Server) profilesRender(w http.ResponseWriter, r *http.Request, status int, errKey, next string) {
	list, err := s.st.Profiles(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := s.page(r, "profiles.title")
	p.D["profiles"] = list
	p.D["next"] = next
	p.D["dataDir"] = s.cfg.DataDir
	if errKey != "" {
		p.Error = i18n.T(p.Lang, errKey)
	}
	s.render(w, status, "profiles", p)
}

// afterProfile is where a learner lands after choosing or creating a profile.
func afterProfile(lang, next string) string {
	if next == "/" || strings.Contains(next, "/profiles/") || strings.Contains(next, "/login/") || strings.Contains(next, "/signup/") {
		return "/" + lang + "/"
	}
	return next
}

func (s *Server) profileCreate(w http.ResponseWriter, r *http.Request) {
	lang := langFrom(r)
	next := localPath(r.PostFormValue("next"))
	u, err := s.st.CreateProfile(r.Context(), r.PostFormValue("name"), lang)
	if errors.Is(err, store.ErrBadName) {
		s.profilesRender(w, r, http.StatusUnprocessableEntity, "profiles.name_bad", next)
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.startSession(w, r, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, afterProfile(lang, next), http.StatusSeeOther) // #nosec G710 -- localPath keeps only a same-site path
}

func (s *Server) profileUse(w http.ResponseWriter, r *http.Request) {
	lang := langFrom(r)
	next := localPath(r.PostFormValue("next"))
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	u, err := s.st.UserByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !store.IsProfile(u)) {
		s.notFound(w, r)
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.startSession(w, r, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	if _, hasCookie := s.cookieValue(r, i18n.CookieName); !hasCookie && i18n.IsSupported(u.Lang) && u.Lang != lang {
		lang = u.Lang
	}
	http.Redirect(w, r, afterProfile(lang, next), http.StatusSeeOther) // #nosec G710 -- localPath keeps only a same-site path
}

// profileDelete removes the signed-in profile and all its progress. Typing
// DELETE is the confirmation; there is no password to ask for.
func (s *Server) profileDelete(w http.ResponseWriter, r *http.Request, u *store.User) {
	lang := langFrom(r)
	if r.PostFormValue("confirm") != "DELETE" {
		s.accountPage(w, r, http.StatusUnprocessableEntity, "", i18n.T(lang, "profiles.delete_bad"))
		return
	}
	if err := s.st.DeleteUser(r.Context(), u.ID); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.setCookie(w, sessionCookie, "", -1, true, http.SameSiteLaxMode)
	p := s.page(r, "account.delete")
	p.User = nil
	p.D["msg"] = i18n.T(lang, "profiles.deleted")
	s.render(w, http.StatusOK, "message", p)
}
