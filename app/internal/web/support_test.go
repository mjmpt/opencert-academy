package web

import (
	"strings"
	"testing"
)

func TestSupportURL(t *testing.T) {
	for in, want := range map[string]string{
		"":                                 "",
		"  https://example.org/donate  ":   "https://example.org/donate",
		"http://example.org/donate":        "",
		"javascript:alert(1)":              "",
		"https://user:pw@example.org/give": "",
		"https:///nohost":                  "",
		"https://:443/donate":              "",
		"example.org/donate":               "",
	} {
		if got := SupportURL(in); got != want {
			t.Errorf("SupportURL(%q) = %q, want %q", in, got, want)
		}
	}
}

// Without OCA_SUPPORT_URL no support link, card or reminder appears.
func TestSupportHiddenByDefault(t *testing.T) {
	e := newEnv(t, false)
	_, body := e.client().get("/en/")
	if strings.Contains(body, "data-support") || strings.Contains(body, "foot-support") {
		t.Error("support elements shown without a support URL")
	}
}

// With a support URL: footer link on every page, the reminder only on
// reading pages, and the account page offers the device-data section.
func TestSupportShown(t *testing.T) {
	const give = "https://donate.example.org/oca"
	e := newEnvWith(t, false, func(c *Config) { c.SupportURL = give })
	c := e.client()
	_, home := c.get("/en/")
	for _, want := range []string{`class="foot-support" href="` + give + `"`, `data-support hidden`, `rel="noopener noreferrer"`} {
		if !strings.Contains(home, want) {
			t.Errorf("home is missing %q", want)
		}
	}
	_, contact := c.get("/en/contact/")
	if !strings.Contains(contact, "foot-support") {
		t.Error("footer support link missing on the contact page")
	}
	if strings.Contains(contact, "data-support hidden") {
		t.Error("reminder rendered on a form page")
	}

	c.signupAndVerify("ana@example.com", "correct horse battery staple 9")
	c.login("ana@example.com", "correct horse battery staple 9")
	_, acct := c.get("/en/account/")
	for _, want := range []string{"data-clear-local", "Clear data on this device", give} {
		if !strings.Contains(acct, want) {
			t.Errorf("account page is missing %q", want)
		}
	}
	if strings.Contains(acct, "data-support hidden") {
		t.Error("reminder rendered on the account page")
	}
}

// The landing page offers the next lesson of the course studied last.
func TestHomeResume(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	c.signupAndVerify("ana@example.com", "correct horse battery staple 9")
	c.login("ana@example.com", "correct horse battery staple 9")
	if _, home := c.get("/en/"); strings.Contains(home, `class="resume"`) {
		t.Error("resume link shown before any progress")
	}
	page := "/en/exams/az-900/lessons/az900-l-1.1/"
	c.post(page, page+"done/", nil)
	_, home := c.get("/en/")
	if !strings.Contains(home, `class="resume"`) || !strings.Contains(home, "/en/exams/az-900/lessons/") {
		t.Fatal("resume link missing after a lesson was marked done")
	}
	if strings.Contains(home, `href="`+page+`"`) {
		t.Error("resume link points at the lesson already done")
	}
}

func TestSupportPageAndNavDonate(t *testing.T) {
	// Hidden by default when no SupportURL is configured.
	e0 := newEnv(t, false)
	c0 := e0.client()
	resp, home := c0.get("/en/")
	if strings.Contains(home, `class="nav-donate"`) {
		t.Error("home navbar should hide Donate button without a support URL")
	}
	if !strings.Contains(home, `<meta name="referrer" content="strict-origin-when-cross-origin">`) {
		t.Error("home page is missing strict referrer meta tag")
	}
	if got := resp.Header.Get("Cross-Origin-Resource-Policy"); got != "same-origin" {
		t.Errorf("Cross-Origin-Resource-Policy = %q, want same-origin", got)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "object-src 'none'") {
		t.Errorf("CSP missing object-src 'none': %q", csp)
	}
	if sresp, _ := c0.get("/en/support/"); sresp.StatusCode != 404 {
		t.Fatalf("/en/support/ status without SupportURL = %d, want 404", sresp.StatusCode)
	}

	// Shown when SupportURL is configured.
	const give = "https://github.com/sponsors/mjmpt"
	e := newEnvWith(t, false, func(c *Config) { c.SupportURL = give })
	c := e.client()
	_, home2 := c.get("/en/")
	if !strings.Contains(home2, `class="nav-donate" href="/en/support/"`) {
		t.Error("home navbar is missing Donate button link when SupportURL is set")
	}
	sresp, body := c.get("/en/support/")
	if sresp.StatusCode != 200 {
		t.Fatalf("/en/support/ status = %d, want 200", sresp.StatusCode)
	}
	for _, want := range []string{
		give,
		`rel="noopener noreferrer external"`,
		`target="_blank"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/en/support/ is missing %q", want)
		}
	}
	if strings.Contains(body, "data-support hidden") {
		t.Error("support reminder rendered on support page")
	}
}
