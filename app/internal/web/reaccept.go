package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"

	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/store"
)

// ---- consent records ----

// keyedHash is HMAC-SHA256(server secret, purpose + ":" + value), in hex. The
// consent record stores client IPs and email addresses only in this form.
func (s *Server) keyedHash(purpose, value string) string {
	m := hmac.New(sha256.New, s.cfg.Secret)
	m.Write([]byte("oca-" + purpose + ":" + value))
	return hex.EncodeToString(m.Sum(nil))
}

// emailHMAC is the keyed hash kept with consent events, so that a later legal
// claim can be matched to an address without keeping the address.
func (s *Server) emailHMAC(email string) string {
	return s.keyedHash("consent-email", strings.ToLower(strings.TrimSpace(email)))
}

// consentEvents builds one event per legal document for this request, in the
// language the documents were served in.
func (s *Server) consentEvents(r *http.Request, email, event, method string) []store.ConsentEvent {
	var out []store.ConsentEvent
	for _, doc := range []string{store.DocTerms, store.DocPrivacy} {
		lang, sum := s.legalSource(doc, langFrom(r))
		out = append(out, store.ConsentEvent{
			Event: event, Document: doc, DocVersion: TermsVersion, DocSHA256: sum, Lang: lang,
			IPHash: s.keyedHash("consent-ip", s.clientIP(r)), UA: r.UserAgent(), Method: method,
			EmailHMAC: s.emailHMAC(email),
		})
	}
	return out
}

// ---- re-acceptance ----

// needsReaccept is true when the user accepted an older terms version (or
// none). Versions are dates (YYYY-MM-DD), so string order is date order.
func needsReaccept(u *store.User) bool { return u.TermsVersion < TermsVersion }

// reacceptExempt lists the pages a user who has not accepted the new terms
// can still use: read the documents, accept, export data, delete the account
// and sign out. Paths are given without the language prefix.
func reacceptExempt(path string) bool {
	switch path {
	case "/terms/", "/privacy/", "/about/", "/terms/accept/", "/logout/", "/account/export/", "/account/delete/":
		return true
	}
	return false
}

func (s *Server) toReaccept(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		http.Redirect(w, r, "/"+langFrom(r)+"/terms/accept/?next="+url.QueryEscape(r.URL.Path), http.StatusSeeOther)
		return
	}
	s.message(w, r, http.StatusForbidden, "reaccept.title", "reaccept.required")
}

func (s *Server) reacceptPage(w http.ResponseWriter, r *http.Request, status int, errMsg string) {
	u := userFrom(r)
	if !needsReaccept(u) {
		http.Redirect(w, r, "/"+langFrom(r)+"/account/", http.StatusSeeOther)
		return
	}
	p := s.page(r, "reaccept.title")
	p.Error = errMsg
	p.D["next"] = localPath(r.FormValue("next"))
	p.D["version"] = TermsVersion
	p.D["previous"] = u.TermsVersion
	s.render(w, status, "reaccept", p)
}

func (s *Server) reacceptForm(w http.ResponseWriter, r *http.Request) {
	s.reacceptPage(w, r, http.StatusOK, "")
}

func (s *Server) reacceptSubmit(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	lang := langFrom(r)
	if !needsReaccept(u) {
		http.Redirect(w, r, "/"+lang+"/account/", http.StatusSeeOther)
		return
	}
	if r.PostFormValue("accept") != "yes" {
		s.reacceptPage(w, r, http.StatusUnprocessableEntity, i18n.T(lang, "signup.terms_required"))
		return
	}
	if err := s.st.AcceptTerms(r.Context(), u.ID, TermsVersion, s.consentEvents(r, u.Email, store.ConsentReaccept, "reaccept-form")); err != nil {
		s.serverError(w, r, err)
		return
	}
	next := localPath(r.PostFormValue("next"))
	if next == "/" || strings.Contains(next, "/terms/accept/") {
		next = "/" + lang + "/account/"
	}
	http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- localPath keeps only a same-site path
}
