package web

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/store"
)

func staticEnv(t *testing.T) *env {
	t.Helper()
	return newEnvWith(t, false, func(c *Config) {
		c.Static = true
		c.Repo = "https://example.test/repo"
	})
}

// TestStaticPages checks the pages that exist only in the browser edition.
func TestStaticPages(t *testing.T) {
	c := staticEnv(t).client()
	for path, want := range map[string]string{
		"/en/exams/clf-c02/practice/": `data-practice="clf-c02"`,
		"/en/progress/":               `data-progress-page`,
		"/en/my/":                     `data-my`,
		"/en/paths/vendor-cisco/":     `data-static-paths`,
		"/en/exams/clf-c02/":          `data-offline`,
		"/en/":                        `data-resume`,
	} {
		resp, body := c.get(path)
		if resp.StatusCode != 200 {
			t.Errorf("%s: status %d", path, resp.StatusCode)
			continue
		}
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %s", path, want)
		}
		if !strings.Contains(body, `http-equiv="Content-Security-Policy"`) {
			t.Errorf("%s: no CSP meta element", path)
		}
		if strings.Contains(body, "/setlang?") || strings.Contains(body, "/settheme?") {
			t.Errorf("%s: links to a server-only route", path)
		}
		if strings.Contains(body, "/login/") || strings.Contains(body, "/contact/") {
			t.Errorf("%s: links to login or contact", path)
		}
	}
	// The practice page asks for questions in the page language only where the
	// course has that language.
	_, body := c.get("/ar/exams/clf-c02/practice/")
	if !strings.Contains(body, "/data/q/ar/clf-c02.json") {
		t.Error("ar practice page does not load the Arabic question file")
	}
}

// TestServerModeUnchanged checks that the hosted site keeps its own routes.
func TestServerModeUnchanged(t *testing.T) {
	c := newEnv(t, false).client()
	_, body := c.get("/en/")
	for _, want := range []string{"/setlang?to=", "/settheme?to="} {
		if !strings.Contains(body, want) {
			t.Errorf("home page lost %s", want)
		}
	}
	if strings.Contains(body, `http-equiv="Content-Security-Policy"`) || strings.Contains(body, "static.js") {
		t.Error("server mode carries browser edition markup")
	}
	if resp, _ := c.get("/en/progress/"); resp.StatusCode != 404 {
		t.Errorf("/en/progress/ in server mode: status %d, want 404", resp.StatusCode)
	}
}

func TestPathsHref(t *testing.T) {
	p := &Page{Lang: "en", Static: true}
	if got := p.PathsHref("", "HPE Aruba Networking"); got != "/en/paths/vendor-hpe-aruba-networking/" {
		t.Errorf("static vendor link %q", got)
	}
	p.Static = false
	if got := p.PathsHref("", "Cisco"); got != "/en/paths/?vendor=Cisco" {
		t.Errorf("server vendor link %q", got)
	}
}

// TestStaticExport writes the whole site and checks that every internal link
// resolves. It takes about half a minute and 300 MB, so it runs only when
// OCA_TEST_EXPORT=1 (the Pages workflow runs the same check on every build).
func TestStaticExport(t *testing.T) {
	if os.Getenv("OCA_TEST_EXPORT") != "1" {
		t.Skip("set OCA_TEST_EXPORT=1 to run the full export")
	}
	root, _ := filepath.Abs(filepath.Join("..", "..", ".."))
	lib, err := content.Load(root)
	if err != nil {
		t.Skip("project content not available:", err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	cfg := Config{BaseURL: "http://example.test", AllowDrafts: true, Static: true, Repo: "https://example.test/repo",
		Secret: []byte("0123456789abcdef0123456789abcdef")}
	srv, err := New(cfg, lib, st, &memMail{}, breachList{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	res, err := srv.Export(out, "/b", func(string, ...any) {})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Missing) > 0 {
		t.Fatalf("%d broken internal links, first: %s", len(res.Missing), res.Missing[0])
	}
	for _, f := range []string{"index.html", "404.html", "sw.js", "manifest.webmanifest", "static/icon-512.png", "data/c/en.json", "en/exams/clf-c02/practice/index.html"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	sw, _ := os.ReadFile(filepath.Join(out, "sw.js"))
	if strings.Contains(string(sw), "__BASE__") {
		t.Error("sw.js still has the base placeholder")
	}
}
