package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"net/http"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"

	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/store"
)

// ---- color theme ----

// themeCookie keeps the choice of visitors who are not signed in. A signed-in
// user's choice lives in the database, so it follows them to every device.
const themeCookie = "oca_theme"

// themeFor returns "system", "light" or "dark" for this request.
func (s *Server) themeFor(r *http.Request) string {
	if u := userFrom(r); u != nil && store.ValidTheme(u.Theme) {
		return u.Theme
	}
	if c, err := r.Cookie(themeCookie); err == nil && store.ValidTheme(c.Value) {
		return c.Value
	}
	return "system"
}

func (s *Server) saveThemeCookie(w http.ResponseWriter, theme string) {
	// #nosec G124 -- Secure follows OCA_SECURE (on in production).
	http.SetCookie(w, &http.Cookie{Name: themeCookie, Value: theme, Path: "/", MaxAge: 365 * 24 * 3600, Secure: s.cfg.Secure, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// setTheme saves a theme choice from the header menu and returns to the page.
// Like /setlang it only changes a display preference, so a plain link is enough.
func (s *Server) setTheme(w http.ResponseWriter, r *http.Request) {
	to := r.URL.Query().Get("to")
	if !store.ValidTheme(to) {
		s.notFound(w, r)
		return
	}
	s.saveThemeCookie(w, to)
	if u := userFrom(r); u != nil {
		if err := s.st.SetTheme(r.Context(), u.ID, to); err != nil {
			s.log.Warn("save theme", "err", err)
		}
	}
	next := localPath(r.URL.Query().Get("next"))
	http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- localPath keeps only a same-site path
}

// accountPrefs saves the profile and preferences form on the account page.
func (s *Server) accountPrefs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	lang := langFrom(r)
	name := strings.TrimSpace(r.PostFormValue("name"))
	if len(name) > store.MaxNameLen || strings.ContainsAny(name, "<>\r\n\t") {
		s.accountPage(w, r, http.StatusUnprocessableEntity, "", i18n.T(lang, "prefs.name_invalid"))
		return
	}
	theme := r.PostFormValue("theme")
	if !store.ValidTheme(theme) {
		theme = "system"
	}
	if err := s.st.SetName(ctx, u.ID, name); err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.st.SetTheme(ctx, u.ID, theme); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.saveThemeCookie(w, theme)
	u.Name, u.Theme = name, theme
	s.accountPage(w, r, http.StatusOK, i18n.T(lang, "prefs.saved"), "")
}

// ---- legal documents ----

// TermsVersion is stored with each new account as proof of what the user
// accepted. Change it whenever terms.md or privacy.md change in substance:
// signed-in users with an older version must accept again (reaccept.go), and
// update the "reaccept.c*" summary keys to say what changed.
const TermsVersion = "2026-12-03"

//go:embed legal
var legalFS embed.FS

// legalDoc returns the rendered terms or privacy notice in lang, falling back
// to English. ok is false when no document exists.
func (s *Server) legalDoc(name, lang string) (template.HTML, bool) {
	if h, ok := s.legal[lang+"/"+name]; ok {
		return h, true
	}
	h, ok := s.legal["en/"+name]
	return h, ok
}

// legalSource returns the language actually served for a legal document
// (lang, or English as the fallback) and the SHA-256 of that exact Markdown.
func (s *Server) legalSource(name, lang string) (string, string) {
	if h, ok := s.legalSHA[lang+"/"+name]; ok {
		return lang, h
	}
	return "en", s.legalSHA["en/"+name]
}

func (s *Server) loadLegal() error {
	s.legal = map[string]template.HTML{}
	s.legalSHA = map[string]string{}
	md := goldmark.New(goldmark.WithExtensions(extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute))), goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	for _, l := range i18n.Supported {
		// privacy-browser and terms-browser are the documents of the static
		// browser edition (no accounts, progress only in the browser); they
		// are not part of consent.
		for _, name := range []string{"terms", "privacy", "privacy-browser", "terms-browser"} {
			raw, err := legalFS.ReadFile("legal/" + l + "/" + name + ".md")
			if err != nil {
				continue
			}
			raw = bytes.ReplaceAll(raw, []byte("{{VERSION}}"), []byte(TermsVersion))
			// The consent record cites this hash: the Markdown exactly as served.
			sum := sha256.Sum256(raw)
			s.legalSHA[l+"/"+name] = hex.EncodeToString(sum[:])
			var buf bytes.Buffer
			// Safe mode (no html.WithUnsafe): raw HTML in the file is dropped.
			if err := md.Convert(raw, &buf); err != nil {
				return err
			}
			s.legal[l+"/"+name] = template.HTML(buf.String()) // #nosec G203 -- our own embedded file, goldmark safe mode
		}
	}
	return nil
}
