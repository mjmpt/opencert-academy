package web

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"opencertacademy.com/oca/internal/auth"
	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/mail"
	"opencertacademy.com/oca/internal/store"
)

type memMail struct {
	mu   sync.Mutex
	msgs []mail.Message
}

func (m *memMail) Send(_ context.Context, msg mail.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.msgs = append(m.msgs, msg)
	return nil
}

func (m *memMail) last(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.msgs) - 1; i >= 0; i-- {
		if m.msgs[i].To == to {
			return m.msgs[i].Text
		}
	}
	return ""
}

type breachList map[string]bool

func (b breachList) Breached(_ context.Context, pw string) (bool, error) { return b[pw], nil }

type env struct {
	t    *testing.T
	ts   *httptest.Server
	mail *memMail
	st   *store.Store
	lib  *content.Library
}

// Only the read-only catalog is shared. Each server gets its own store and config.
var testLibrary = sync.OnceValues(func() (*content.Library, error) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		return nil, err
	}
	return content.Load(root)
})

func newEnv(t *testing.T, private bool) *env {
	t.Helper()
	return newEnvWith(t, private, nil)
}

// newEnvWith is newEnv with a hook that may change the config first.
func newEnvWith(t *testing.T, private bool, tweak func(*Config)) *env {
	t.Helper()
	lib, err := testLibrary()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	mm := &memMail{}
	cfg := Config{
		BaseURL: "http://example.test", Private: private, AllowDrafts: true,
		Allowlist: map[string]bool{"ana@example.com": true, "bo@example.com": true},
		Secret:    []byte("0123456789abcdef0123456789abcdef"),
		Admins:    map[string]bool{"ana@example.com": true},
		ContactTo: "team@example.test",
	}
	if tweak != nil {
		tweak(&cfg)
	}
	srv, err := New(cfg, lib, st, mm, breachList{"Password-123456": true}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &env{t, ts, mm, st, lib}
}

type client struct {
	e *env
	c *http.Client
}

func (e *env) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e, &http.Client{Jar: jar}}
}

func (c *client) get(path string) (*http.Response, string) {
	c.e.t.Helper()
	resp, err := c.c.Get(c.e.ts.URL + path)
	if err != nil {
		c.e.t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(b)
}

var csrfRe = regexp.MustCompile(`name="csrf" value="([0-9a-f]+)"`)

// post submits a form, taking the CSRF token from the page at formPage.
func (c *client) post(formPage, action string, vals url.Values) (*http.Response, string) {
	c.e.t.Helper()
	_, page := c.get(formPage)
	m := csrfRe.FindStringSubmatch(page)
	if m == nil {
		c.e.t.Fatalf("no csrf token on %s", formPage)
	}
	if vals == nil {
		vals = url.Values{}
	}
	vals.Set("csrf", m[1])
	// Send Origin as a browser does on a same-origin form POST.
	req, _ := http.NewRequest(http.MethodPost, c.e.ts.URL+action, strings.NewReader(vals.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", c.e.ts.URL)
	resp, err := c.c.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(b)
}

var linkRe = regexp.MustCompile(`http://example\.test(/\S+/)`)

func (c *client) signupAndVerify(email, pw string) {
	c.e.t.Helper()
	resp, body := c.post("/en/signup/", "/en/signup/", url.Values{"email": {email}, "password": {pw}, "terms": {"yes"}, "age": {"yes"}})
	if resp.StatusCode != 200 || !strings.Contains(body, "Check your email") {
		c.e.t.Fatalf("signup: %d %s", resp.StatusCode, body)
	}
	m := linkRe.FindStringSubmatch(c.e.mail.last(email))
	if m == nil {
		c.e.t.Fatal("no verification link sent")
	}
	resp, body = c.post(m[1], m[1], nil)
	if resp.StatusCode != 200 || !strings.Contains(body, "Email confirmed") {
		c.e.t.Fatalf("verify: %d", resp.StatusCode)
	}
}

func (c *client) login(email, pw string) *http.Response {
	c.e.t.Helper()
	resp, _ := c.post("/en/login/", "/en/login/", url.Values{"email": {email}, "password": {pw}})
	return resp
}

func TestSecurityHeaders(t *testing.T) {
	e := newEnv(t, true)
	resp, _ := e.client().get("/en/about/")
	for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "Permissions-Policy", "X-Frame-Options"} {
		if resp.Header.Get(h) == "" {
			t.Errorf("missing header %s", h)
		}
	}
	if csp := resp.Header.Get("Content-Security-Policy"); strings.Contains(csp, "unsafe-inline") {
		t.Errorf("CSP allows unsafe-inline: %s", csp)
	}
}

func TestLanguageRedirect(t *testing.T) {
	e := newEnv(t, false)
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, _ := http.NewRequest("GET", e.ts.URL+"/", nil)
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if loc := resp.Header.Get("Location"); loc != "/pt-br/" {
		t.Errorf("redirect to %q, want /pt-br/", loc)
	}
	if resp, _ := e.client().get("/xx/"); resp.StatusCode != 404 {
		t.Errorf("unsupported language: %d", resp.StatusCode)
	}
}

func TestPublicPagesInEveryLanguage(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	for _, l := range []string{"en", "pt-br", "es"} {
		for _, p := range []string{"/", "/exams/az-900/", "/exams/az-900/lessons/az900-l-2.3/", "/about/", "/privacy/", "/terms/", "/login/", "/signup/"} {
			if resp, _ := c.get("/" + l + p); resp.StatusCode != 200 {
				t.Errorf("GET /%s%s = %d", l, p, resp.StatusCode)
			}
		}
	}
	if resp, _ := c.get("/en/exams/nope/"); resp.StatusCode != 404 {
		t.Error("unknown exam should be 404")
	}
}

func TestPrivateModeRequiresLogin(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	c.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, _ := c.get("/en/exams/az-900/")
	if resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "/en/login/") {
		t.Fatalf("anonymous access in private mode: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestSignupRules(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	cases := []struct {
		email, pw, terms, age, want string
	}{
		{"stranger@example.com", "a long enough passphrase 1", "yes", "yes", "invited testers"},
		{"ana@example.com", "short", "yes", "yes", "at least 12"},
		{"ana@example.com", "Password-123456", "yes", "yes", "data breaches"},
		{"ana@example.com", "a long enough passphrase 1", "yes", "", "Confirm your age"},
		{"not-an-email", "a long enough passphrase 1", "yes", "yes", "valid email"},
	}
	for _, x := range cases {
		resp, body := c.post("/en/signup/", "/en/signup/", url.Values{"email": {x.email}, "password": {x.pw}, "terms": {x.terms}, "age": {x.age}})
		if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, x.want) {
			t.Errorf("signup %q/%q: %d, want message %q", x.email, x.pw, resp.StatusCode, x.want)
		}
	}
	// A fresh server: the sign-up rate limit above allows five tries per hour.
	c = newEnv(t, true).client()
	resp, body := c.post("/en/signup/", "/en/signup/", url.Values{"email": {"ana@example.com"}, "password": {"a long enough passphrase 1"}, "age": {"yes"}})
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "accept the Terms of Use") {
		t.Errorf("sign-up without accepting the terms: %d", resp.StatusCode)
	}
	// Character-type rules: long enough but no digit.
	resp, body = c.post("/en/signup/", "/en/signup/", url.Values{"email": {"ana@example.com"}, "password": {"no digits in this one"}, "terms": {"yes"}, "age": {"yes"}})
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "does not meet every rule") {
		t.Errorf("weak password at sign-up: %d", resp.StatusCode)
	}
	if !strings.Contains(body, `data-rule="digit"`) {
		t.Error("sign-up form lacks the password rule list")
	}
}

// Search, the popular section and the course intro render for visitors.
func TestSearchPopularIntro(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	for q, want := range map[string]string{"AZ900": "/en/exams/az-900/", "sy0-801": "/en/exams/secplus-v8/", "200-301": "/en/exams/ccna-v2/"} {
		resp, body := c.get("/en/search/?q=" + url.QueryEscape(q))
		if resp.StatusCode != 200 || !strings.Contains(body, want) {
			t.Errorf("search %q: %d, want a link to %s", q, resp.StatusCode, want)
		}
	}
	if _, body := c.get("/en/search/?q=zzzz"); !strings.Contains(body, "No course matches") {
		t.Error("search without hits shows no message")
	}
	// The landing page names no course as the place to start: it offers the
	// whole catalog, grouped by vendor, and the ranking only once it comes
	// from real usage (a fresh database has none).
	_, body := c.get("/en/")
	if !strings.Contains(body, `href="#catalog"`) || !strings.Contains(body, `id="v-microsoft"`) || !strings.Contains(body, `href="/en/search/"`) {
		t.Error("landing page lacks the explore link, the vendor groups or the search link")
	}
	if strings.Contains(body, `id="popular"`) || strings.Contains(body, "Start with") {
		t.Error("landing page shows a starter ranking or a named starting course")
	}
	// Start-here tiles carry a skill area each and the catalog rows carry
	// their areas, so app.js can filter the catalog by area.
	for _, dom := range []string{"cloud", "security", "networking", "ai", "development", "business"} {
		if !strings.Contains(body, `data-start="`+dom+`"`) || !strings.Contains(body, `data-dfilter="`+dom+`"`) {
			t.Errorf("start tile for %s missing", dom)
		}
	}
	if !regexp.MustCompile(`data-aliases="[^"]*HyperV[^"]*"`).MatchString(body) {
		t.Error("catalog filter lacks the Windows Server course aliases")
	}
	if !regexp.MustCompile(`data-pal-text="[^"]*HyperV[^"]*"`).MatchString(body) {
		t.Error("server-rendered palette lacks the Windows Server aliases")
	}
	if !strings.Contains(body, `data-domains="cloud"`) || !strings.Contains(body, `data-domains="business"`) || !strings.Contains(body, `data-dchip`) {
		t.Error("catalog rows lack area data or the clear chip")
	}
	if _, body := c.get("/en/exams/cysa/"); !strings.Contains(body, "About this course") || !strings.Contains(body, "Our suggested target") {
		t.Error("course page lacks the intro or the simulation facts")
	}
}

func TestCSRFAndOrigin(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	c.get("/en/login/") // gets the CSRF cookie
	resp, err := c.c.PostForm(e.ts.URL+"/en/login/", url.Values{"email": {"ana@example.com"}, "password": {"x"}})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("POST without CSRF token = %d, want 403", resp.StatusCode)
	}

	_, page := c.get("/en/login/")
	tok := csrfRe.FindStringSubmatch(page)[1]
	req, _ := http.NewRequest("POST", e.ts.URL+"/en/login/", strings.NewReader(url.Values{"csrf": {tok}, "email": {"a@b.c"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://evil.example")
	resp, err = c.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("cross-origin POST = %d, want 403", resp.StatusCode)
	}
}

// Pages with a token form must not send "Referrer-Policy: no-referrer": browsers
// then post with "Origin: null", which the Origin check refuses (found in the
// browser on 2026-11-21: email confirmation always failed with 403).
func TestTokenPagesKeepOrigin(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	for _, p := range []string{"/en/verify/abc/"} {
		resp, _ := c.get(p)
		if got := resp.Header.Get("Referrer-Policy"); got == "no-referrer" || got == "" {
			t.Errorf("%s Referrer-Policy = %q", p, got)
		}
	}
}

func TestFullStudyFlowAndIsolation(t *testing.T) {
	e := newEnv(t, true)
	ana := e.client()
	ana.signupAndVerify("ana@example.com", "correct horse battery staple 9")

	if resp := ana.login("ana@example.com", "wrong password here"); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", resp.StatusCode)
	}
	if resp := ana.login("ana@example.com", "correct horse battery staple 9"); resp.StatusCode != 200 || !strings.HasSuffix(resp.Request.URL.Path, "/account/") {
		t.Fatalf("login: %d %s", resp.StatusCode, resp.Request.URL.Path)
	}

	// Start a simulation.
	resp, page := ana.post("/en/exams/az-900/", "/en/exams/az-900/simulations/", nil)
	if resp.StatusCode != 200 || !strings.Contains(resp.Request.URL.Path, "/sim/") {
		t.Fatalf("start simulation: %d %s", resp.StatusCode, resp.Request.URL.Path)
	}
	simPath := resp.Request.URL.Path
	if strings.Contains(page, "explanation") || strings.Contains(page, "is-answer") {
		t.Fatal("the simulation page must not reveal answers")
	}

	// Answer every question with option "a".
	sig := regexp.MustCompile(`name="sig" value="([0-9a-f]+)"`).FindStringSubmatch(page)
	if sig == nil {
		t.Fatal("no signature on the simulation page")
	}
	vals := url.Values{"sig": {sig[1]}}
	names := regexp.MustCompile(`name="(q_[a-z0-9-]+)"`).FindAllStringSubmatch(page, -1)
	for _, n := range names {
		vals.Set(n[1], "a")
	}
	resp, body := ana.post(simPath, simPath, vals)
	if resp.StatusCode != 200 || !strings.HasSuffix(resp.Request.URL.Path, "/result/") {
		t.Fatalf("submit: %d %s", resp.StatusCode, resp.Request.URL.Path)
	}
	if !regexp.MustCompile(`\d+ of \d+ correct`).MatchString(body) {
		t.Fatal("result page has no score")
	}
	resultPath := resp.Request.URL.Path

	// A tampered signature is refused.
	if resp, _ := ana.post("/en/exams/az-900/", "/en/exams/az-900/simulations/", nil); resp.StatusCode == 200 {
		_, p2 := ana.get(resp.Request.URL.Path)
		_ = p2
		r2, _ := ana.post(resp.Request.URL.Path, resp.Request.URL.Path, url.Values{"sig": {"00"}})
		if r2.StatusCode != http.StatusBadRequest {
			t.Errorf("bad signature accepted: %d", r2.StatusCode)
		}
	}

	// Another user cannot see Ana's attempt or result.
	bo := e.client()
	bo.signupAndVerify("bo@example.com", "another long passphrase 2")
	bo.login("bo@example.com", "another long passphrase 2")
	for _, p := range []string{simPath, resultPath} {
		if resp, _ := bo.get(p); resp.StatusCode != http.StatusNotFound {
			t.Errorf("user B GET %s = %d, want 404", p, resp.StatusCode)
		}
	}

	// Report a problem.
	qid := regexp.MustCompile(`az900-q-\d{4}`).FindString(body)
	resp, _ = ana.post(resultPath, "/en/report/", url.Values{"item": {qid}, "message": {"The source says otherwise."}, "next": {resultPath}})
	if resp.StatusCode != 200 {
		t.Errorf("report: %d", resp.StatusCode)
	}
	if reports, _ := e.st.OpenReports(context.Background()); len(reports) != 1 {
		t.Errorf("want one report, got %d", len(reports))
	}

	// Export contains the attempt; delete removes the account.
	resp, data := ana.get("/en/account/export/")
	var exp map[string]any
	if err := json.Unmarshal([]byte(data), &exp); err != nil || resp.Header.Get("Content-Disposition") == "" {
		t.Fatalf("export: %v", err)
	}
	if sims, _ := exp["simulations"].([]any); len(sims) < 1 {
		t.Error("export lacks simulations")
	}
	resp, body = ana.post("/en/account/", "/en/account/delete/", url.Values{"confirm": {"DELETE"}, "current": {"correct horse battery staple 9"}})
	if resp.StatusCode != 200 || !strings.Contains(body, "was deleted") {
		t.Fatalf("delete: %d", resp.StatusCode)
	}
	if resp := ana.login("ana@example.com", "correct horse battery staple 9"); resp.StatusCode != http.StatusUnauthorized {
		t.Error("deleted account can still sign in")
	}
}

func TestPasswordResetFlow(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	c.signupAndVerify("ana@example.com", "first long passphrase 1")
	c.login("ana@example.com", "first long passphrase 1")
	other := e.client()
	other.login("ana@example.com", "first long passphrase 1")

	resp, body := c.post("/en/reset/", "/en/reset/", url.Values{"email": {"ana@example.com"}})
	if resp.StatusCode != 200 || !strings.Contains(body, "If an account uses this address") {
		t.Fatalf("reset request: %d", resp.StatusCode)
	}
	// Unknown address gets the same answer.
	_, body2 := c.post("/en/reset/", "/en/reset/", url.Values{"email": {"nobody@example.com"}})
	if !strings.Contains(body2, "If an account uses this address") {
		t.Error("reset form reveals whether an address exists")
	}
	code := regexp.MustCompile(`\b(\d{8})\b`).FindStringSubmatch(e.mail.last("ana@example.com"))[1]
	form := func(code, pw, pw2 string) url.Values {
		return url.Values{"email": {"ana@example.com"}, "code": {code}, "password": {pw}, "password2": {pw2}}
	}
	// Mismatched confirmation and a weak password are refused before the code is used.
	if resp, _ := c.post("/en/reset/", "/en/reset/code/", form(code, "second long passphrase 2", "other")); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("mismatched passwords: %d", resp.StatusCode)
	}
	if resp, _ := c.post("/en/reset/", "/en/reset/code/", form(code, "weakpassword", "weakpassword")); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("weak password: %d", resp.StatusCode)
	}
	wrong := "00000000"
	if wrong == code {
		wrong = "11111111"
	}
	if resp, _ := c.post("/en/reset/", "/en/reset/code/", form(wrong, "second long passphrase 2", "second long passphrase 2")); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong code: %d", resp.StatusCode)
	}
	resp, _ = c.post("/en/reset/", "/en/reset/code/", form(code[:4]+" "+code[4:], "second long passphrase 2", "second long passphrase 2"))
	if resp.StatusCode != 200 {
		t.Fatalf("reset with code: %d", resp.StatusCode)
	}
	if resp, _ := c.post("/en/reset/", "/en/reset/code/", form(code, "third long passphrase 3", "third long passphrase 3")); resp.StatusCode != http.StatusBadRequest {
		t.Error("reset code worked twice")
	}
	// The other device was signed out.
	other.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if resp, _ := other.get("/en/account/"); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("old session survived the reset: %d", resp.StatusCode)
	}
	if resp := c.login("ana@example.com", "second long passphrase 2"); resp.StatusCode != 200 {
		t.Error("new password does not work")
	}
}

func TestLoginLockout(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	c.signupAndVerify("ana@example.com", "first long passphrase 1")
	for i := 0; i < 5; i++ {
		c.login("ana@example.com", "wrong password here")
	}
	resp, body := c.post("/en/login/", "/en/login/", url.Values{"email": {"ana@example.com"}, "password": {"first long passphrase 1"}})
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(body, "Too many failed attempts") {
		t.Errorf("lockout not applied: %d", resp.StatusCode)
	}
}

func TestLocalPath(t *testing.T) {
	for in, want := range map[string]string{
		"/en/account/": "/en/account/", "//evil.com": "/", "https://evil.com": "/", "/\\evil.com": "/", "": "/", "javascript:alert(1)": "/",
		"/%2f%2fevil.com": "/", "/%5cevil.com": "/", "/%2Fevil.com": "/",
	} {
		if got := localPath(in); got != want {
			t.Errorf("localPath(%q) = %q, want %q", in, got, want)
		}
	}
}

var _ = auth.NoBreachCheck{}
