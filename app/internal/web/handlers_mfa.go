package web

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/qr"
	"opencertacademy.com/oca/internal/store"
)

// Two-step sign-in with an authenticator app (TOTP, RFC 6238).
//
// Sign-in: a right password for an account with TOTP on does not start a
// session. It issues a 5-minute single-use "mfa" token in an HttpOnly,
// SameSite=Strict cookie and asks for a code. A wrong code counts as a failed
// sign-in (same lockout as passwords). A recovery code works in the same field.
//
// Setup needs the current password, so a stolen session alone cannot turn
// TOTP on and lock the owner out. Disabling needs the password and a code.

const (
	mfaCookie = "oca_mfa"
	mfaTTL    = 5 * time.Minute
	issuer    = "OpenCert Academy"
)

func totpAD(userID int64) []byte { return []byte("totp:" + strconv.FormatInt(userID, 10)) }

func (s *Server) startCodeStep(w http.ResponseWriter, r *http.Request, u *store.User, next string) {
	tok, err := s.st.CreateToken(r.Context(), u.ID, store.PurposeMFA, mfaTTL)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.setCookie(w, mfaCookie, tok, int(mfaTTL.Seconds()), true, http.SameSiteStrictMode)
	http.Redirect(w, r, "/"+langFrom(r)+"/login/code/?next="+url.QueryEscape(next), http.StatusSeeOther)
}

// pendingMFA returns the user waiting for the second step, if the cookie holds
// a valid token.
func (s *Server) pendingMFA(r *http.Request) (*store.User, string, error) {
	c, err := r.Cookie(s.cookieName(mfaCookie))
	if err != nil || len(c.Value) != 64 {
		return nil, "", store.ErrNotFound
	}
	uid, err := s.st.PeekToken(r.Context(), c.Value, store.PurposeMFA)
	if err != nil {
		return nil, "", err
	}
	u, err := s.st.UserByID(r.Context(), uid)
	return u, c.Value, err
}

func (s *Server) loginCodeForm(w http.ResponseWriter, r *http.Request) {
	if _, _, err := s.pendingMFA(r); err != nil {
		http.Redirect(w, r, "/"+langFrom(r)+"/login/", http.StatusSeeOther)
		return
	}
	p := s.page(r, "mfa.title")
	p.D["next"] = localPath(r.URL.Query().Get("next"))
	s.render(w, http.StatusOK, "login_code", p)
}

func (s *Server) loginCodeSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	lang := langFrom(r)
	u, tok, err := s.pendingMFA(r)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.serverError(w, r, err)
			return
		}
		s.message(w, r, http.StatusBadRequest, "login.title", "mfa.expired")
		return
	}
	if !s.allow(w, r, "mfa-ip:"+s.clientKey(r), 20, 10*time.Minute) ||
		!s.allow(w, r, "mfa-acct:"+strconv.FormatInt(u.ID, 10), 10, 15*time.Minute) {
		return
	}
	p := s.page(r, "mfa.title")
	next := localPath(r.PostFormValue("next"))
	p.D["next"] = next
	if time.Now().Before(u.LockedUntil) {
		p.Error = i18n.T(lang, "login.locked")
		s.render(w, http.StatusUnauthorized, "login_code", p)
		return
	}
	if s.cfg.Private && !s.cfg.Allowlist[u.Email] {
		s.message(w, r, http.StatusForbidden, "login.title", "login.failed")
		return
	}
	ok, err := s.checkSecondFactor(ctx, u, r.PostFormValue("code"))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if !ok {
		if err := s.st.RecordFailedLogin(ctx, u.ID); err != nil {
			s.serverError(w, r, err)
			return
		}
		p.Error = i18n.T(lang, "mfa.wrong")
		s.render(w, http.StatusUnauthorized, "login_code", p)
		return
	}
	if _, err := s.st.ConsumeToken(ctx, tok, store.PurposeMFA); err != nil {
		// Used by a parallel request in the meantime: start over.
		s.message(w, r, http.StatusBadRequest, "login.title", "mfa.expired")
		return
	}
	if err := s.st.ResetFailedLogins(ctx, u.ID); err != nil {
		s.log.Warn("reset failed logins", "err", err)
	}
	s.setCookie(w, mfaCookie, "", -1, true, http.SameSiteStrictMode)
	if err := s.startSession(w, r, u); err != nil {
		s.serverError(w, r, err)
		return
	}
	if next == "/" || strings.Contains(next, "/login/") {
		next = "/" + lang + "/account/"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// checkSecondFactor accepts an app code (once per time step) or an unused
// recovery code.
func (s *Server) checkSecondFactor(ctx context.Context, u *store.User, code string) (bool, error) {
	if auth.LooksLikeRecoveryCode(code) {
		err := s.st.UseRecoveryCode(ctx, u.ID, auth.HashRecoveryCode(code))
		if errors.Is(err, store.ErrNotFound) {
			return false, nil
		}
		if err == nil {
			s.send(ctx, u.Email, u.Lang, "mail.recovery_used_subject", "mail.recovery_used_body", s.cfg.BaseURL+"/"+u.Lang+"/account/")
		}
		return err == nil, err
	}
	secret, err := s.openTOTP(ctx, u.ID)
	if err != nil {
		return false, err
	}
	step, ok := auth.CheckTOTP(secret, code, time.Now())
	if !ok {
		return false, nil
	}
	if err := s.st.UseTOTPStep(ctx, u.ID, step); errors.Is(err, store.ErrNotFound) {
		return false, nil // this code (or a later one) was already used
	} else if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Server) openTOTP(ctx context.Context, userID int64) ([]byte, error) {
	sealed, _, err := s.st.TOTPSecret(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.seal.Open(sealed, totpAD(userID))
}

// ---- account: set up, confirm, turn off, new recovery codes ----

func (s *Server) totpSetup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	lang := langFrom(r)
	if !s.allow(w, r, "totp-setup:"+strconv.FormatInt(u.ID, 10), 5, 15*time.Minute) {
		return
	}
	if u.TOTPEnabled {
		http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
		return
	}
	if !auth.CheckPassword(r.PostFormValue("current"), u.PasswordHash) {
		s.accountPage(w, r, http.StatusUnauthorized, "", i18n.T(lang, "account.wrong_password"))
		return
	}
	secret, err := auth.NewTOTPSecret()
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	sealed, err := s.seal.Seal(secret, totpAD(u.ID))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.st.SetPendingTOTP(ctx, u.ID, sealed); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.renderTOTPSetup(w, r, http.StatusOK, secret, "")
}

func (s *Server) renderTOTPSetup(w http.ResponseWriter, r *http.Request, status int, secret []byte, errMsg string) {
	u := userFrom(r)
	p := s.page(r, "mfa.setup_title")
	p.Error = errMsg
	p.D["key"] = auth.SecretText(secret)
	// otpauth: is not on html/template's list of safe URL schemes; the link is
	// built here from our own values, so it is marked as trusted.
	uri := auth.TOTPURI(issuer, u.Email, secret)
	p.D["uri"] = template.URL(uri) // #nosec G203 -- built from our own values
	// The QR code is drawn on the server as inline SVG (no script, no image
	// request, nothing leaves the page). Very long addresses may not fit;
	// the key and the link above still work then.
	if code, err := qr.Encode(uri); err == nil {
		p.D["qr"] = template.HTML(code.SVG(i18n.T(p.Lang, "mfa.qr_alt"))) // #nosec G203 -- SVG built by internal/qr, label escaped
	}
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, status, "totp_setup", p)
}

func (s *Server) totpEnable(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	lang := langFrom(r)
	if !s.allow(w, r, "totp-enable:"+strconv.FormatInt(u.ID, 10), 10, 15*time.Minute) {
		return
	}
	if u.TOTPEnabled {
		http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
		return
	}
	secret, err := s.openTOTP(ctx, u.ID)
	if errors.Is(err, store.ErrNotFound) {
		http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
		return
	} else if err != nil {
		s.serverError(w, r, err)
		return
	}
	step, ok := auth.CheckTOTP(secret, r.PostFormValue("code"), time.Now())
	if !ok {
		s.renderTOTPSetup(w, r, http.StatusUnprocessableEntity, secret, i18n.T(lang, "mfa.wrong"))
		return
	}
	codes, hashes, err := auth.NewRecoveryCodes()
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.st.EnableTOTP(ctx, u.ID, hashes); err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.st.UseTOTPStep(ctx, u.ID, step); err != nil {
		s.log.Warn("record totp step", "err", err)
	}
	// Other devices signed in before TOTP was on lose their sessions.
	if cur := sessionFrom(r); cur != nil {
		if err := s.st.DeleteOtherSessions(ctx, u.ID, cur.IDHash); err != nil {
			s.log.Warn("end other sessions", "err", err)
		}
	}
	s.send(ctx, u.Email, u.Lang, "mail.totp_on_subject", "mail.totp_on_body", s.cfg.BaseURL+"/"+u.Lang+"/account/")
	s.renderCodes(w, r, codes, "mfa.enabled")
}

func (s *Server) renderCodes(w http.ResponseWriter, r *http.Request, codes []string, flashKey string) {
	p := s.page(r, "mfa.codes_title")
	p.Flash = i18n.T(p.Lang, flashKey)
	p.D["codes"] = codes
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, http.StatusOK, "totp_codes", p)
}

func (s *Server) totpDisable(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	lang := langFrom(r)
	if !s.allow(w, r, "totp-disable:"+strconv.FormatInt(u.ID, 10), 5, 15*time.Minute) {
		return
	}
	if !u.TOTPEnabled {
		http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
		return
	}
	if !auth.CheckPassword(r.PostFormValue("current"), u.PasswordHash) {
		s.accountPage(w, r, http.StatusUnauthorized, "", i18n.T(lang, "account.wrong_password"))
		return
	}
	ok, err := s.checkSecondFactor(ctx, u, r.PostFormValue("code"))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if !ok {
		s.accountPage(w, r, http.StatusUnauthorized, "", i18n.T(lang, "mfa.wrong"))
		return
	}
	if err := s.st.DisableTOTP(ctx, u.ID); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.send(ctx, u.Email, u.Lang, "mail.totp_off_subject", "mail.totp_off_body", s.cfg.BaseURL+"/"+u.Lang+"/reset/")
	http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
}

func (s *Server) totpNewCodes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	lang := langFrom(r)
	if !s.allow(w, r, "totp-codes:"+strconv.FormatInt(u.ID, 10), 5, 15*time.Minute) {
		return
	}
	if !u.TOTPEnabled {
		http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
		return
	}
	if !auth.CheckPassword(r.PostFormValue("current"), u.PasswordHash) {
		s.accountPage(w, r, http.StatusUnauthorized, "", i18n.T(lang, "account.wrong_password"))
		return
	}
	codes, hashes, err := auth.NewRecoveryCodes()
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.st.ReplaceRecoveryCodes(ctx, u.ID, hashes); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.renderCodes(w, r, codes, "mfa.codes_new")
}
