package web

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/i18n"
	m "opencertacademy.com/oca/internal/mail"
	"opencertacademy.com/oca/internal/store"
)

const verifyTTL = 24 * time.Hour

func normEmail(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) > 254 || len(s) < 3 {
		return "", false
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || !strings.Contains(s, "@") {
		return "", false
	}
	return strings.ToLower(s), true
}

func (s *Server) send(ctx context.Context, to, lang, subjectKey, bodyKey, link string) {
	err := s.mail.Send(ctx, m.Message{To: to, Subject: i18n.T(lang, subjectKey), Text: i18n.T(lang, bodyKey, link)})
	if err != nil {
		s.log.Error("mail send failed", "template", subjectKey, "err", err)
	}
}

// ---- sign in ----

func (s *Server) loginForm(w http.ResponseWriter, r *http.Request) {
	if userFrom(r) != nil {
		http.Redirect(w, r, "/"+langFrom(r)+"/account/", http.StatusSeeOther)
		return
	}
	p := s.page(r, "login.title")
	p.D["next"] = localPath(r.URL.Query().Get("next"))
	s.render(w, http.StatusOK, "login", p)
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := s.page(r, "login.title")
	next := localPath(r.PostFormValue("next"))
	p.D["next"] = next
	email, _ := normEmail(r.PostFormValue("email"))
	p.D["email"] = email
	pw := r.PostFormValue("password")

	if !s.allow(w, r, "login-ip:"+s.clientKey(r), 20, 10*time.Minute) ||
		!s.allow(w, r, "login-acct:"+email, 10, 15*time.Minute) {
		return
	}
	fail := func(key string) {
		p.Error = i18n.T(p.Lang, key)
		s.render(w, http.StatusUnauthorized, "login", p)
	}
	u, err := s.st.UserByEmail(ctx, email)
	if errors.Is(err, store.ErrNotFound) || email == "" || len(pw) > auth.MaxPasswordLen {
		auth.CheckPassword(pw, auth.DummyHash) // same timing as a real check
		fail("login.failed")
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	if time.Now().Before(u.LockedUntil) {
		fail("login.locked")
		return
	}
	if s.cfg.Private && !s.cfg.Allowlist[u.Email] {
		fail("login.failed")
		return
	}
	if !auth.CheckPassword(pw, u.PasswordHash) {
		if err := s.st.RecordFailedLogin(ctx, u.ID); err != nil {
			// The lockout counter did not move: refuse rather than allow unlimited guesses.
			s.serverError(w, r, err)
			return
		}
		fail("login.failed")
		return
	}
	if u.TOTPEnabled {
		// The password was right; the failure counter stays until the code is
		// right too, so guessing codes still counts towards the lockout.
		s.startCodeStep(w, r, u, next)
		return
	}
	if err := s.st.ResetFailedLogins(ctx, u.ID); err != nil {
		s.log.Warn("reset failed logins", "err", err)
	}
	if err := s.startSession(w, r, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	if next == "/" || strings.Contains(next, "/login/") {
		next = "/" + p.Lang + "/account/"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// startSession issues a fresh session ID (never reusing one from before login)
// and ends the session the browser had, if any.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, u *store.User) error {
	if c, err := r.Cookie(s.cookieName(sessionCookie)); err == nil {
		if err := s.st.DeleteSession(r.Context(), c.Value); err != nil {
			return err
		}
	}
	token, err := s.st.CreateSession(r.Context(), u.ID, r.UserAgent())
	if err != nil {
		return err
	}
	s.setCookie(w, sessionCookie, token, int(store.SessionTTL.Seconds()), true, http.SameSiteLaxMode)
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(s.cookieName(sessionCookie)); err == nil {
		if err := s.st.DeleteSession(r.Context(), c.Value); err != nil {
			// The cookie is cleared below, but the server-side session would survive.
			s.serverError(w, r, err)
			return
		}
	}
	s.setCookie(w, sessionCookie, "", -1, true, http.SameSiteLaxMode)
	http.Redirect(w, r, "/"+langFrom(r)+"/", http.StatusSeeOther)
}

// ---- sign up ----

func (s *Server) signupForm(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "signup.title")
	s.render(w, http.StatusOK, "signup", p)
}

func (s *Server) signupSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := s.page(r, "signup.title")
	if !s.allow(w, r, "signup-ip:"+s.clientKey(r), 5, time.Hour) {
		return
	}
	email, ok := normEmail(r.PostFormValue("email"))
	p.D["email"] = r.PostFormValue("email")
	pw := r.PostFormValue("password")
	bad := func(key string) {
		p.Error = i18n.T(p.Lang, key)
		s.render(w, http.StatusUnprocessableEntity, "signup", p)
	}
	if !ok {
		bad("signup.email_invalid")
		return
	}
	// Consent is checked on the server too: the disabled button is only a
	// convenience and a crafted POST must fail the same way.
	if r.PostFormValue("terms") != "yes" {
		bad("signup.terms_required")
		return
	}
	if r.PostFormValue("age") != "yes" {
		bad("signup.age_required")
		return
	}
	if s.cfg.Private && !s.cfg.Allowlist[email] {
		bad("signup.not_allowed")
		return
	}
	if key := s.passwordProblem(ctx, pw); key != "" {
		bad(key)
		return
	}
	if !s.allow(w, r, "signup-mail:"+email, 3, time.Hour) {
		return
	}
	existing, err := s.st.UserByEmail(ctx, email)
	if err == nil {
		// Same answer as a new sign-up, so the form does not reveal which
		// addresses have accounts. The owner gets a heads-up instead.
		s.send(ctx, existing.Email, existing.Lang, "mail.exists_subject", "mail.exists_body", s.cfg.BaseURL+"/"+existing.Lang+"/reset/")
		s.message(w, r, http.StatusOK, "signup.title", "signup.check_email")
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		s.serverError(w, r, err)
		return
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	u, err := s.st.CreateUser(ctx, email, hash, p.Lang)
	if errors.Is(err, store.ErrEmailTaken) {
		s.message(w, r, http.StatusOK, "signup.title", "signup.check_email")
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	// Proof of consent: the accepted version on the account, plus one chained
	// consent event per document (terms, privacy) with the hash of the text.
	if err := s.st.AcceptTerms(ctx, u.ID, TermsVersion, s.consentEvents(r, email, store.ConsentAccept, "signup-form")); err != nil {
		// No account without a consent record.
		if derr := s.st.DeleteUser(ctx, u.ID); derr != nil {
			s.log.Error("remove account after failed consent record", "err", derr)
		}
		s.serverError(w, r, err)
		return
	}
	if theme := s.themeFor(r); theme != "system" {
		if err := s.st.SetTheme(ctx, u.ID, theme); err != nil {
			s.log.Warn("save theme", "err", err)
		}
	}
	if err := s.sendVerify(ctx, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.message(w, r, http.StatusOK, "signup.title", "signup.check_email")
}

func (s *Server) sendVerify(ctx context.Context, u *store.User) error {
	token, err := s.st.CreateToken(ctx, u.ID, store.PurposeVerify, verifyTTL)
	if err != nil {
		return err
	}
	s.send(ctx, u.Email, u.Lang, "mail.verify_subject", "mail.verify_body", s.cfg.BaseURL+"/"+u.Lang+"/verify/"+token+"/")
	return nil
}

// passwordProblem returns the message key for an unacceptable password, or "".
// If the breach service is down, the password is accepted and the failure logged.
func (s *Server) passwordProblem(ctx context.Context, pw string) string {
	switch auth.ValidatePassword(pw) {
	case auth.ErrPasswordShort:
		return "signup.short"
	case auth.ErrPasswordLong:
		return "signup.long"
	case auth.ErrPasswordWeak:
		return "pw.weak"
	}
	breached, err := s.breach.Breached(ctx, pw)
	if err != nil {
		s.log.Warn("breach check unavailable", "err", err)
		return ""
	}
	if breached {
		return "signup.breached"
	}
	return ""
}

// tokenReferrerPolicy keeps token URLs out of the Referer header sent to other
// sites. It must not be "no-referrer": browsers then send "Origin: null" on the
// form POST, and the Origin check rejects it.
const tokenReferrerPolicy = "same-origin"

// ---- email verification ----
// The link opens a page with a button. Only the POST uses the token, so mail
// scanners that prefetch links do not consume it.

func (s *Server) verifyForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", tokenReferrerPolicy)
	p := s.page(r, "verify.title")
	p.D["token"] = r.PathValue("token")
	s.render(w, http.StatusOK, "verify", p)
}

func (s *Server) verifySubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", tokenReferrerPolicy)
	if !s.allow(w, r, "token-ip:"+s.clientKey(r), 20, 10*time.Minute) {
		return
	}
	uid, err := s.st.ConsumeToken(r.Context(), r.PathValue("token"), store.PurposeVerify)
	if err != nil {
		s.message(w, r, http.StatusBadRequest, "error.title", "verify.bad")
		return
	}
	if err := s.st.MarkVerified(r.Context(), uid); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.message(w, r, http.StatusOK, "verify.title", "verify.ok")
}

// ---- password reset ----

func (s *Server) resetForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "reset", s.page(r, "reset.title"))
}

// Password reset by email code. Step 1 sends an 8-digit code to the address
// if it has an account; the answer is the same either way (no account
// enumeration). Step 2 takes the address, the code and the new password. A
// code is valid for resetCodeTTL, works once, and dies after
// store.MaxResetTries wrong guesses; requests are rate limited per address
// and per client. Only an HMAC of the code (keyed with the server secret and
// bound to the user) is stored. Two-step sign-in stays on after a reset: the
// next sign-in still asks for the authenticator code or a recovery code.

func (s *Server) resetSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.allow(w, r, "reset-ip:"+s.clientKey(r), 5, time.Hour) {
		return
	}
	email, ok := normEmail(r.PostFormValue("email"))
	if ok && s.lim.Allow("reset-mail:"+email, 3, time.Hour) {
		if u, err := s.st.UserByEmail(ctx, email); err == nil {
			code, err := newResetCode()
			if err != nil {
				s.serverError(w, r, err)
				return
			}
			if err := s.st.SetResetCode(ctx, u.ID, s.resetCodeHash(u.ID, code), resetCodeTTL); err != nil {
				s.serverError(w, r, err)
				return
			}
			s.send(ctx, u.Email, u.Lang, "mail.reset_subject", "mail.reset_code_body", code)
		}
	}
	p := s.page(r, "reset.title")
	p.D["email"] = email
	p.Flash = i18n.T(p.Lang, "reset.code_sent")
	s.render(w, http.StatusOK, "reset_code", p)
}

func (s *Server) resetCodeSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !s.allow(w, r, "reset-code-ip:"+s.clientKey(r), 20, 10*time.Minute) {
		return
	}
	p := s.page(r, "reset.title")
	email, _ := normEmail(r.PostFormValue("email"))
	p.D["email"] = email
	code := strings.Join(strings.Fields(r.PostFormValue("code")), "")
	pw := r.PostFormValue("password")
	fail := func(status int, key string) {
		p.Error = i18n.T(p.Lang, key)
		s.render(w, status, "reset_code", p)
	}
	if email == "" {
		fail(http.StatusBadRequest, "reset.code_bad")
		return
	}
	if !s.allow(w, r, "reset-code-mail:"+email, 10, time.Hour) {
		return
	}
	if pw != r.PostFormValue("password2") {
		fail(http.StatusUnprocessableEntity, "reset.mismatch")
		return
	}
	if key := s.passwordProblem(ctx, pw); key != "" {
		fail(http.StatusUnprocessableEntity, key)
		return
	}
	u, err := s.st.UserByEmail(ctx, email)
	if errors.Is(err, store.ErrNotFound) {
		fail(http.StatusBadRequest, "reset.code_bad")
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.st.UseResetCode(ctx, u.ID, s.resetCodeHash(u.ID, code)); errors.Is(err, store.ErrCodeInvalid) {
		fail(http.StatusBadRequest, "reset.code_bad")
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.st.SetPassword(ctx, u.ID, hash); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.st.MarkVerified(ctx, u.ID) // the code proved control of the mailbox
	s.send(ctx, u.Email, u.Lang, "mail.pwchanged_subject", "mail.pwchanged_body", s.cfg.BaseURL+"/"+u.Lang+"/reset/")
	s.setCookie(w, sessionCookie, "", -1, true, http.SameSiteLaxMode)
	s.message(w, r, http.StatusOK, "reset.title", "reset.done")
}

const resetCodeTTL = 15 * time.Minute

// newResetCode returns 8 random decimal digits. Rejection sampling (only
// bytes below 250, which divides evenly by 10) keeps every digit equally
// likely; the code lives 15 minutes and dies after 5 wrong guesses.
func newResetCode() (string, error) {
	out := make([]byte, 8)
	for i := range out {
		for {
			var b [1]byte
			if _, err := rand.Read(b[:]); err != nil {
				return "", err
			}
			if b[0] < 250 {
				out[i] = '0' + b[0]%10
				break
			}
		}
	}
	return string(out), nil
}

// resetCodeHash binds a code to one user with the server secret, so a copy of
// the database does not reveal codes and a code is useless for another account.
func (s *Server) resetCodeHash(userID int64, code string) string {
	m := hmac.New(sha256.New, s.cfg.Secret)
	fmt.Fprintf(m, "reset-code:%d:%s", userID, code)
	return hex.EncodeToString(m.Sum(nil))
}
