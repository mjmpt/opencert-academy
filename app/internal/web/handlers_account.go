package web

import (
	"encoding/json"
	"net/http"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/i18n"
)

func (s *Server) accountPage(w http.ResponseWriter, r *http.Request, status int, flash, errMsg string) {
	ctx := r.Context()
	u := userFrom(r)
	p := s.page(r, "account.title")
	p.Flash, p.Error = flash, errMsg
	attempts, err := s.st.ListAttempts(ctx, u.ID, 20)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	sessions, err := s.st.ListSessions(ctx, u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	consents, err := s.st.ConsentEvents(ctx, u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p.D["consents"] = consents
	names := map[string]string{}
	for _, e := range s.lib.Registry.Exams {
		names[e.ID] = e.Name
	}
	p.D["attempts"] = attempts
	p.D["examNames"] = names
	p.D["sessions"] = sessions
	p.D["codesLeft"] = 0
	if u.TOTPEnabled {
		n, err := s.st.RecoveryCodesLeft(ctx, u.ID)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		p.D["codesLeft"] = n
	}
	p.D["current"] = ""
	if cur := sessionFrom(r); cur != nil {
		p.D["current"] = cur.IDHash
	}
	s.render(w, status, "account", p)
}

func (s *Server) account(w http.ResponseWriter, r *http.Request) {
	s.accountPage(w, r, http.StatusOK, "", "")
}

func (s *Server) accountResend(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if !s.allow(w, r, "resend:"+u.Email, 3, time.Hour) {
		return
	}
	if !u.EmailVerified {
		if err := s.sendVerify(r.Context(), u); err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	s.accountPage(w, r, http.StatusOK, i18n.T(langFrom(r), "account.resent"), "")
}

func (s *Server) accountPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	lang := langFrom(r)
	if !s.allow(w, r, "pwchange:"+u.Email, 5, 15*time.Minute) {
		return
	}
	if !auth.CheckPassword(r.PostFormValue("current"), u.PasswordHash) {
		s.accountPage(w, r, http.StatusUnauthorized, "", i18n.T(lang, "account.wrong_password"))
		return
	}
	pw := r.PostFormValue("password")
	if key := s.passwordProblem(ctx, pw); key != "" {
		s.accountPage(w, r, http.StatusUnprocessableEntity, "", i18n.T(lang, key))
		return
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	// SetPassword ends every session, this one included; then this device
	// gets a new one so the user stays signed in here.
	if err := s.st.SetPassword(ctx, u.ID, hash); err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.startSession(w, r, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.send(ctx, u.Email, u.Lang, "mail.pwchanged_subject", "mail.pwchanged_body", s.cfg.BaseURL+"/"+u.Lang+"/reset/")
	http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
}

func (s *Server) accountEndSession(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if err := s.st.DeleteSessionByHash(r.Context(), u.ID, r.PostFormValue("session")); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/"+langFrom(r)+"/account/", http.StatusSeeOther)
}

func (s *Server) accountExport(w http.ResponseWriter, r *http.Request) {
	data, err := s.st.Export(r.Context(), userFrom(r).ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="opencert-academy-data.json"`)
	w.Header().Set("Cache-Control", "no-store")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(data)
}

func (s *Server) accountDelete(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	lang := langFrom(r)
	if s.cfg.Local {
		s.profileDelete(w, r, u)
		return
	}
	if r.PostFormValue("confirm") != "DELETE" || !auth.CheckPassword(r.PostFormValue("current"), u.PasswordHash) {
		if needsReaccept(u) {
			s.reacceptPage(w, r, http.StatusUnprocessableEntity, i18n.T(lang, "account.wrong_password"))
			return
		}
		s.accountPage(w, r, http.StatusUnprocessableEntity, "", i18n.T(lang, "account.wrong_password"))
		return
	}
	// Consent rows stay (without the user id); a withdraw event is added first.
	if err := s.st.DeleteUserWithConsent(r.Context(), u.ID, "account-delete", s.keyedHash("consent-ip", s.clientIP(r)), r.UserAgent()); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.setCookie(w, sessionCookie, "", -1, true, http.SameSiteLaxMode)
	p := s.page(r, "account.delete")
	p.User = nil
	p.D["msg"] = i18n.T(lang, "account.deleted")
	s.render(w, http.StatusOK, "message", p)
}
