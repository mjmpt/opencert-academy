package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// A theme picked while signed out applies through a cookie; once signed in,
// the account's saved theme wins and follows the user.
func TestThemePreference(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	_, body := c.get("/en/")
	if strings.Contains(body, `data-theme=`) {
		t.Fatal("default should follow the system (no data-theme attribute)")
	}
	c.get("/settheme?to=dark&next=/en/")
	if _, body = c.get("/en/about/"); !strings.Contains(body, `data-theme="dark"`) {
		t.Fatal("cookie theme not applied")
	}
	if resp, _ := c.get("/settheme?to=neon&next=/en/"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown theme: %d", resp.StatusCode)
	}

	c.signupAndVerify("ana@example.com", "a long enough passphrase 1")
	c.login("ana@example.com", "a long enough passphrase 1")
	u, err := e.st.UserByEmail(t.Context(), "ana@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if u.Theme != "dark" {
		t.Errorf("theme chosen before sign-up not saved: %q", u.Theme)
	}
	if u.TermsVersion != TermsVersion || u.TermsAcceptedAt == nil {
		t.Errorf("terms acceptance not recorded: %q %v", u.TermsVersion, u.TermsAcceptedAt)
	}

	resp, body := c.post("/en/account/", "/en/account/prefs/", url.Values{"name": {"Ana Souza"}, "theme": {"light"}})
	if resp.StatusCode != 200 || !strings.Contains(body, `data-theme="light"`) {
		t.Fatalf("prefs: %d", resp.StatusCode)
	}
	u, _ = e.st.UserByEmail(t.Context(), "ana@example.com")
	if u.Theme != "light" || u.Name != "Ana Souza" {
		t.Errorf("prefs not stored: %q %q", u.Theme, u.Name)
	}
	if resp, _ := c.post("/en/account/", "/en/account/prefs/", url.Values{"name": {"<b>x</b>"}, "theme": {"dark"}}); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("markup in name accepted: %d", resp.StatusCode)
	}
}

func TestLegalPages(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	for _, l := range []string{"en", "pt-br", "es"} {
		for _, p := range []string{"/terms/", "/privacy/"} {
			resp, body := c.get("/" + l + p)
			if resp.StatusCode != 200 || !strings.Contains(body, TermsVersion) || !strings.Contains(body, `class="legal`) {
				t.Errorf("GET /%s%s = %d, legal document missing", l, p, resp.StatusCode)
			}
		}
	}
}
