// Package web serves the site: server-rendered HTML, a little JavaScript, no
// client framework.
package web

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/i18n"
	"opencertacademy.com/oca/internal/mail"
	"opencertacademy.com/oca/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

type Config struct {
	BaseURL     string          // public origin, e.g. https://opencertacademy.com
	Secure      bool            // HTTPS: Secure cookies with __Host- prefix, HSTS
	Private     bool            // Phase 1: only allowlisted accounts can sign up and browse
	Allowlist   map[string]bool // lowercase emails
	AllowDrafts bool            // include draft items in simulations (private preview)
	TrustProxy  bool            // read the client IP from CF-Connecting-IP / X-Forwarded-For
	Secret      []byte          // HMAC key for CSRF tokens and question-set signatures
	Admins      map[string]bool // lowercase emails that may use /admin/ (also need a confirmed email and two-step sign-in)
	ContactTo   string          // team mailbox for Contact page messages; empty: stored only (read them on /admin/contact/)
	// SupportURL is the project's donation page (https only). Empty: no
	// support link, card or reminder anywhere on the site.
	SupportURL string
	// Local is the offline desktop app (`oca local`): one person's computer,
	// local profiles instead of accounts, no email, no network calls, and
	// only requests addressed to the loopback host are answered.
	Local bool
	// DataDir is shown on the profiles page in local mode: the folder that
	// holds the database with every profile's progress.
	DataDir string
	// Static builds the browser edition (`oca static`): pages are rendered
	// once into files, progress lives in the learner's browser (static.js),
	// and there are no forms that post to a server.
	Static bool
	// Base is the path the static site is served under, e.g.
	// "/opencert-academy" on GitHub Pages ("" at the root of a domain).
	Base string
	// Repo is the public source repository; the static site links to its
	// issue tracker for problem reports.
	Repo string
}

type Server struct {
	cfg    Config
	lib    *content.Library
	st     *store.Store
	mail   mail.Mailer
	breach auth.BreachChecker
	lim    *auth.Limiter
	seal   *auth.Sealer
	log    *slog.Logger
	tmpl   map[string]*template.Template
	legal  map[string]template.HTML // "lang/terms", "lang/privacy"
	// legalSHA holds the SHA-256 (hex) of each served legal Markdown file.
	legalSHA map[string]string
	palette  []paletteItem
	shared   map[string][]byte // browser-only dictionaries and course outlines
	assets   map[string]string // file name -> content hash for cache busting
	mux      *http.ServeMux
	pop      popularCache // "most popular" ranking, refreshed hourly
}

func New(cfg Config, lib *content.Library, st *store.Store, m mail.Mailer, breach auth.BreachChecker, log *slog.Logger) (*Server, error) {
	if len(cfg.Secret) < 32 {
		return nil, errors.New("secret must be at least 32 bytes")
	}
	s := &Server{cfg: cfg, lib: lib, st: st, mail: m, breach: breach, lim: auth.NewLimiter(), log: log, mux: http.NewServeMux()}
	seal, err := auth.NewSealer(cfg.Secret)
	if err != nil {
		return nil, err
	}
	s.seal = seal
	s.palette = s.buildPalette()
	if err := s.loadAssets(); err != nil {
		return nil, err
	}
	if err := s.loadLegal(); err != nil {
		return nil, err
	}
	if err := s.parseTemplates(); err != nil {
		return nil, err
	}
	if s.cfg.Static {
		if err := s.sharedAssets(); err != nil {
			return nil, err
		}
	}
	s.routes()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	h := s.recover(s.logRequests(s.headers(s.withSession(s.mux))))
	if s.cfg.Local {
		h = loopbackOnly(h)
	}
	return h
}

// loopbackOnly answers only requests whose Host is the loopback address. The
// local server listens on 127.0.0.1, but a web page the learner opens could
// point a domain name at 127.0.0.1 (DNS rebinding) and read the answers; the
// Host header of such a request names that domain, so it is refused here.
func loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.Trim(host, "[]")
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			http.Error(w, "OpenCert Academy answers only on this computer (http://127.0.0.1).", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	m := s.mux
	m.HandleFunc("GET /{$}", s.root)
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	m.HandleFunc("GET /setlang", s.setLang)
	m.HandleFunc("GET /settheme", s.setTheme)
	m.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, s.asset("icon.svg"), http.StatusMovedPermanently)
	})
	m.HandleFunc("GET /static/{file}", s.static)
	m.HandleFunc("GET /static/course/{exam}/{file}", s.courseAsset)

	pub := func(pattern string, h http.HandlerFunc) { m.Handle(pattern, s.lang(h)) }
	member := func(pattern string, h http.HandlerFunc) { m.Handle(pattern, s.lang(s.gate(h))) }
	user := func(pattern string, h http.HandlerFunc) { m.Handle(pattern, s.lang(s.requireUser(h))) }

	pub("GET /{lang}/{$}", s.home) // landing page: open even in private mode
	pub("GET /{lang}/about/{$}", s.textPage("about"))
	pub("GET /{lang}/support/{$}", s.supportPage)
	pub("GET /{lang}/privacy/{$}", s.textPage("privacy"))
	pub("GET /{lang}/terms/{$}", s.textPage("terms"))
	pub("GET /{lang}/search/{$}", s.search) // public like the catalog on the landing page
	pub("GET /{lang}/paths/{$}", s.paths)   // public certification path graph (goal 11)
	if s.cfg.Static {
		// Browser edition: read-only pages; static.js keeps the progress.
		pub("GET /{lang}/paths/{sel}/{$}", s.pathsStatic)
		pub("GET /{lang}/my/{$}", s.myStatic)
		pub("GET /{lang}/progress/{$}", s.progressStatic)
		pub("GET /{lang}/exams/{exam}/{$}", s.examPage)
		pub("GET /{lang}/exams/{exam}/lessons/{lesson}/{$}", s.lessonPage)
		pub("GET /{lang}/exams/{exam}/practice/{$}", s.practiceStatic)
		return
	}
	user("GET /{lang}/my/{$}", s.myCourses)
	member("GET /{lang}/exams/{exam}/{$}", s.examPage)
	member("GET /{lang}/exams/{exam}/lessons/{lesson}/{$}", s.lessonPage)

	user("POST /{lang}/exams/{exam}/simulations/{$}", s.simStart)
	user("GET /{lang}/sim/{id}/{$}", s.simPage)
	user("POST /{lang}/sim/{id}/{$}", s.simSubmit)
	user("GET /{lang}/sim/{id}/result/{$}", s.simResult)
	user("POST /{lang}/report/{$}", s.report)
	user("POST /{lang}/exams/{exam}/lessons/{lesson}/done/{$}", s.lessonDone)

	user("GET /{lang}/account/{$}", s.account)
	user("POST /{lang}/account/prefs/{$}", s.accountPrefs)
	user("GET /{lang}/account/export/{$}", s.accountExport)
	user("POST /{lang}/account/delete/{$}", s.accountDelete)
	pub("POST /{lang}/logout/{$}", s.logout)

	if s.cfg.Local {
		// Offline desktop app: profiles replace sign-in. The sign-in and
		// sign-up addresses lead to the profile list, so every existing link
		// still works. No email, password, two-step, contact or admin pages.
		pub("GET /{lang}/profiles/{$}", s.profilesPage)
		pub("POST /{lang}/profiles/{$}", s.profileCreate)
		pub("POST /{lang}/profiles/{id}/use/{$}", s.profileUse)
		pub("GET /{lang}/login/{$}", s.toProfiles)
		pub("GET /{lang}/signup/{$}", s.toProfiles)
		return
	}

	pub("GET /{lang}/contact/{$}", s.contactForm)
	pub("POST /{lang}/contact/{$}", s.contactSubmit)
	pub("GET /{lang}/login/{$}", s.loginForm)
	pub("POST /{lang}/login/{$}", s.loginSubmit)
	pub("GET /{lang}/login/code/{$}", s.loginCodeForm)
	pub("POST /{lang}/login/code/{$}", s.loginCodeSubmit)
	pub("GET /{lang}/signup/{$}", s.signupForm)
	pub("POST /{lang}/signup/{$}", s.signupSubmit)
	pub("GET /{lang}/verify/{token}/{$}", s.verifyForm)
	pub("POST /{lang}/verify/{token}/{$}", s.verifySubmit)
	pub("GET /{lang}/reset/{$}", s.resetForm)
	pub("POST /{lang}/reset/{$}", s.resetSubmit)
	pub("POST /{lang}/reset/code/{$}", s.resetCodeSubmit)
	user("GET /{lang}/terms/accept/{$}", s.reacceptForm)
	user("POST /{lang}/terms/accept/{$}", s.reacceptSubmit)

	user("POST /{lang}/account/resend/{$}", s.accountResend)
	user("POST /{lang}/account/password/{$}", s.accountPassword)
	user("POST /{lang}/account/sessions/end/{$}", s.accountEndSession)
	user("POST /{lang}/account/2fa/setup/{$}", s.totpSetup)
	user("POST /{lang}/account/2fa/enable/{$}", s.totpEnable)
	user("POST /{lang}/account/2fa/disable/{$}", s.totpDisable)
	user("POST /{lang}/account/2fa/codes/{$}", s.totpNewCodes)

	admin := func(pattern string, h http.HandlerFunc) { m.Handle(pattern, s.lang(s.requireUser(s.requireAdmin(h)))) }
	admin("GET /{lang}/admin/reports/{$}", s.adminReports)
	admin("POST /{lang}/admin/reports/{id}/resolve/{$}", s.adminResolve)
	admin("GET /{lang}/admin/contact/{$}", s.adminContact)
	admin("POST /{lang}/admin/contact/{id}/handled/{$}", s.adminContactHandled)
}

// ---- context ----

type ctxKey int

const (
	keyUser ctxKey = iota
	keySession
	keyCSRF
	keyLang
)

func userFrom(r *http.Request) *store.User {
	u, _ := r.Context().Value(keyUser).(*store.User)
	return u
}

func sessionFrom(r *http.Request) *store.Session {
	x, _ := r.Context().Value(keySession).(*store.Session)
	return x
}

func langFrom(r *http.Request) string {
	if l, ok := r.Context().Value(keyLang).(string); ok {
		return l
	}
	return "en"
}

// ---- cookies ----

func (s *Server) cookieName(base string) string {
	if s.cfg.Secure {
		return "__Host-" + base
	}
	return base
}

func (s *Server) setCookie(w http.ResponseWriter, name, value string, maxAge int, httpOnly bool, same http.SameSite) {
	// #nosec G124 -- Secure follows OCA_SECURE (on in production, off only for http://localhost development).
	http.SetCookie(w, &http.Cookie{
		Name: s.cookieName(name), Value: value, Path: "/", MaxAge: maxAge,
		Secure: s.cfg.Secure, HttpOnly: httpOnly, SameSite: same,
	})
}

// cookieValue reads a cookie by its base name, accepting the __Host-
// prefixed form used in secure mode and the plain name from before. The
// prefixed name is tried first, so a cookie planted by a subdomain under
// the plain name cannot shadow the real one.
func (s *Server) cookieValue(r *http.Request, base string) (string, bool) {
	for _, name := range []string{s.cookieName(base), base} {
		if c, err := r.Cookie(name); err == nil {
			return c.Value, true
		}
	}
	return "", false
}

const (
	sessionCookie = "oca_session"
	csrfCookie    = "oca_csrf"
)

// ---- middleware ----

func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "path", r.URL.Path, "err", fmt.Sprint(v), "stack", string(debug.Stack()))
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

// logRequests logs method, path (never the query string, which can hold
// tokens), status and duration. No IP address is logged.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		path := r.URL.Path
		if i := strings.Index(path, "/verify/"); i >= 0 {
			path = path[:i] + "/verify/[token]/"
		}
		s.log.Info("req", "method", r.Method, "path", path, "status", sw.status, "ms", time.Since(start).Milliseconds())
	})
}

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), interest-cohort=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if s.cfg.Secure {
			h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		}
		next.ServeHTTP(w, r)
	})
}

// withSession resolves the session cookie and makes sure a CSRF cookie exists.
// State-changing requests must carry a matching CSRF token.
func (s *Server) withSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if c, err := r.Cookie(s.cookieName(sessionCookie)); err == nil && c.Value != "" {
			u, sess, err := s.st.SessionUser(ctx, c.Value)
			if err == nil {
				if s.cfg.Private && !s.cfg.Allowlist[strings.ToLower(u.Email)] {
					if err := s.st.DeleteSession(ctx, c.Value); err != nil {
						s.log.Warn("end session outside allowlist", "err", err)
					}
				} else {
					ctx = context.WithValue(ctx, keyUser, u)
					ctx = context.WithValue(ctx, keySession, sess)
				}
			}
		}
		csrfVal := ""
		if c, err := r.Cookie(s.cookieName(csrfCookie)); err == nil && len(c.Value) == 64 {
			csrfVal = c.Value
		} else {
			b := make([]byte, 32)
			rand.Read(b)
			csrfVal = hex.EncodeToString(b)
			s.setCookie(w, csrfCookie, csrfVal, 0, true, http.SameSiteStrictMode)
		}
		ctx = context.WithValue(ctx, keyCSRF, s.csrfToken(csrfVal))
		r = r.WithContext(ctx)

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			if !s.sameOrigin(r) || !hmac.Equal([]byte(r.PostFormValue("csrf")), []byte(s.csrfToken(csrfVal))) {
				s.message(w, r, http.StatusForbidden, "error.title", "error.csrf")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) csrfToken(cookieVal string) string {
	m := hmac.New(sha256.New, s.cfg.Secret)
	m.Write([]byte("csrf:" + cookieVal))
	return hex.EncodeToString(m.Sum(nil))
}

// sameOrigin rejects cross-site form posts when the browser sends Origin.
func (s *Server) sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" || o == "null" {
		return o == ""
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" {
		return false
	}
	if s.cfg.Secure && u.Scheme != "https" {
		return false
	}
	if base, err := url.Parse(s.cfg.BaseURL); err == nil && base.Host != "" && base.Scheme == u.Scheme && base.Host == u.Host {
		return true
	}
	return u.Host == r.Host
}

// lang checks the {lang} path segment.
func (s *Server) lang(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l := r.PathValue("lang")
		if !i18n.IsSupported(l) {
			s.notFound(w, r)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), keyLang, l))
		if u := userFrom(r); u != nil && !s.cfg.Local && needsReaccept(u) && !reacceptExempt(stripLang(r.URL.Path)) {
			s.toReaccept(w, r)
			return
		}
		next(w, r)
	})
}

// gate lets anyone in on a public site, and only signed-in users in private mode.
func (s *Server) gate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Private && userFrom(r) == nil {
			s.toLogin(w, r)
			return
		}
		next(w, r)
	}
}

func (s *Server) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if userFrom(r) == nil {
			if r.Method == http.MethodGet {
				s.toLogin(w, r)
			} else {
				s.message(w, r, http.StatusForbidden, "error.title", "error.forbidden")
			}
			return
		}
		next(w, r)
	}
}

func (s *Server) toLogin(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/"+langFrom(r)+"/login/?next="+url.QueryEscape(r.URL.Path), http.StatusSeeOther)
}

// clientKey identifies a client for rate limiting. It is a hash kept only in
// memory, never logged or stored.
func (s *Server) clientKey(r *http.Request) string {
	sum := sha256.Sum256([]byte(s.clientIP(r)))
	return hex.EncodeToString(sum[:8])
}

// clientIP is the client address (from the proxy header when trusted). It is
// never logged or stored as is.
func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		// Only a value that parses as an IP counts; anything else in the
		// proxy headers is ignored and the peer address decides.
		xff := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0])
		for _, v := range []string{r.Header.Get("CF-Connecting-IP"), xff} {
			if ip := net.ParseIP(strings.TrimSpace(v)); ip != nil {
				return ip.String()
			}
		}
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip != "" {
		return ip
	}
	if parsed := net.ParseIP(r.RemoteAddr); parsed != nil {
		return parsed.String()
	}
	return ip
}

func (s *Server) allow(w http.ResponseWriter, r *http.Request, key string, limit int, span time.Duration) bool {
	if s.lim.Allow(key, limit, span) {
		return true
	}
	w.Header().Set("Retry-After", fmt.Sprint(int(span.Seconds())))
	s.message(w, r, http.StatusTooManyRequests, "error.title", "error.rate")
	return false
}

// ---- static assets ----

// Hash and export the same bytes so offline caches also update when a
// course is added or renamed. JSON encoding escapes script delimiters.
func (s *Server) assetBytes(p string) ([]byte, error) {
	b, err := staticFS.ReadFile(p)
	if err != nil || !s.cfg.Static || p != "static/app.js" {
		return b, err
	}
	data, err := json.Marshal(s.palette)
	if err != nil {
		return nil, err
	}
	const marker = "/*OCA_PALETTE*/[]"
	if bytes.Count(b, []byte(marker)) != 1 {
		return nil, errors.New("missing or duplicate palette marker")
	}
	return bytes.Replace(b, []byte(marker), data, 1), nil
}

func (s *Server) loadAssets() error {
	s.assets = map[string]string{}
	return fs.WalkDir(staticFS, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := s.assetBytes(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		s.assets[strings.TrimPrefix(p, "static/")] = hex.EncodeToString(sum[:6])
		return nil
	})
}

func (s *Server) static(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if s.cfg.Static {
		if _, key, ok := strings.Cut(name, "-"); ok && s.assetFile(key) == name {
			name = key
		}
	}
	if b, ok := s.shared[name]; ok {
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(b))
		return
	}
	if _, ok := s.assets[name]; !ok {
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Get("v") == s.assets[name] {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	if s.cfg.Static && name == "app.js" {
		b, err := s.assetBytes("static/app.js")
		if err != nil {
			http.Error(w, "asset unavailable", http.StatusInternalServerError)
			return
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(b))
		return
	}
	http.ServeFileFS(w, r, staticFS, "static/"+name)
}

func (s *Server) courseAsset(w http.ResponseWriter, r *http.Request) {
	exam, file := r.PathValue("exam"), r.PathValue("file")
	a, ok := s.lib.CourseAssetByURL("/static/course/" + exam + "/" + file)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(w, r, a.Name, time.Time{}, bytes.NewReader(a.Data))
}

// An older service worker evicts other versions of the same path. Keep
// downloaded pages working by giving scripts and styles distinct paths.
func (s *Server) assetFile(name string) string {
	if s.cfg.Static && s.assets[name] != "" && (s.shared[name] != nil || strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".css")) {
		return s.assets[name] + "-" + name
	}
	return name
}

func (s *Server) asset(name string) string {
	if f := s.assetFile(name); f != name {
		return "/static/" + f
	}
	return "/static/" + name + "?v=" + s.assets[name]
}

// ---- language helpers ----

func (s *Server) root(w http.ResponseWriter, r *http.Request) {
	l := i18n.Detect(r)
	if u := userFrom(r); u != nil && i18n.IsSupported(u.Lang) {
		if _, has := s.cookieValue(r, i18n.CookieName); !has {
			l = u.Lang
		}
	}
	w.Header().Add("Vary", "Accept-Language, Cookie, CF-IPCountry")
	http.Redirect(w, r, "/"+l+"/", http.StatusFound)
}

// setLang saves an explicit language choice and returns to the same page in
// that language.
func (s *Server) setLang(w http.ResponseWriter, r *http.Request) {
	to := r.URL.Query().Get("to")
	if !i18n.IsSupported(to) {
		s.notFound(w, r)
		return
	}
	s.setCookie(w, i18n.CookieName, to, 365*24*3600, true, http.SameSiteLaxMode)
	if u := userFrom(r); u != nil {
		if err := s.st.SetLang(r.Context(), u.ID, to); err != nil {
			s.log.Warn("save language", "err", err)
		}
	}
	next := localPath(r.URL.Query().Get("next"))
	http.Redirect(w, r, "/"+to+next, http.StatusSeeOther) // #nosec G710 -- localPath keeps only a same-site path
}

// localPath keeps only a same-site path (no scheme, no host, no //).
func localPath(p string) string {
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.ContainsAny(p, "\\\r\n") {
		return "/"
	}
	// Encoded forms must not smuggle a host-relative path past the raw
	// checks: /%2f%2fevil.com decodes to //evil.com, /%5cevil.com to /\evil.com.
	if dec, err := url.PathUnescape(p); err == nil && (strings.HasPrefix(dec, "//") || strings.Contains(dec, "\\")) {
		return "/"
	}
	if u, err := url.Parse(p); err != nil || u.Host != "" || u.Scheme != "" {
		return "/"
	}
	return p
}

// stripLang removes the /{lang} prefix: "/pt-br/exams/az-900/" -> "/exams/az-900/".
func stripLang(p string) string {
	parts := strings.SplitN(strings.TrimPrefix(p, "/"), "/", 2)
	if len(parts) == 2 && i18n.IsSupported(parts[0]) {
		return "/" + parts[1]
	}
	return "/"
}
