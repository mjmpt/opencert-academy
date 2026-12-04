package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func newLocalEnv(t *testing.T) *env {
	t.Helper()
	return newEnvWith(t, false, func(c *Config) {
		c.Local = true
		c.DataDir = "/home/learner/.config/OpenCertAcademy"
		c.ContactTo = ""
	})
}

// The offline app has profiles instead of accounts: sign-in addresses lead to
// the profile list, a profile needs only a name, and online-only pages are gone.
func TestLocalProfiles(t *testing.T) {
	e := newLocalEnv(t)
	c := e.client()

	resp, body := c.get("/en/login/?next=/en/my/")
	if resp.StatusCode != 200 || !strings.Contains(body, "Profiles on this computer") || !strings.Contains(body, `name="next" value="/en/my/"`) {
		t.Fatalf("login should show the profile list with next kept: %d", resp.StatusCode)
	}
	if !strings.Contains(body, "/home/learner/.config/OpenCertAcademy") {
		t.Error("profile page does not show the data folder")
	}
	for _, path := range []string{"/en/contact/", "/en/reset/", "/en/admin/reports/"} {
		if resp, _ := c.get(path); resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusSeeOther {
			t.Errorf("%s answered %d in local mode", path, resp.StatusCode)
		}
	}
	if resp, _ := c.get("/en/contact/"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("contact page answered %d in local mode", resp.StatusCode)
	}

	resp, body = c.post("/en/profiles/", "/en/profiles/", url.Values{"name": {""}})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("empty name: %d", resp.StatusCode)
	}
	resp, body = c.post("/en/profiles/", "/en/profiles/", url.Values{"name": {"Ana"}, "next": {"/en/my/"}})
	if resp.StatusCode != 200 || resp.Request.URL.Path != "/en/my/" {
		t.Fatalf("create profile: %d at %s", resp.StatusCode, resp.Request.URL.Path)
	}
	if !strings.Contains(body, "Switch profile") || strings.Contains(body, "/en/contact/") {
		t.Error("header should offer Switch profile and no Contact link")
	}

	_, body = c.get("/en/account/")
	if strings.Contains(body, "profile.invalid") || strings.Contains(body, `name="current"`) || strings.Contains(body, "/account/2fa/") {
		t.Error("account page shows email, password or two-step parts in local mode")
	}

	// A second person picks their own profile from the list.
	other := e.client()
	other.post("/en/profiles/", "/en/profiles/", url.Values{"name": {"Bo"}})
	_, body = c.get("/en/profiles/")
	if !strings.Contains(body, ">Ana<") || !strings.Contains(body, ">Bo<") {
		t.Fatal("profile list should name both profiles")
	}

	// Deleting needs DELETE typed, no password.
	resp, _ = c.post("/en/account/", "/en/account/delete/", url.Values{"confirm": {"nope"}})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("delete without DELETE: %d", resp.StatusCode)
	}
	resp, body = c.post("/en/account/", "/en/account/delete/", url.Values{"confirm": {"DELETE"}})
	if resp.StatusCode != 200 || !strings.Contains(body, "removed from this computer") {
		t.Fatalf("delete profile: %d", resp.StatusCode)
	}
	_, body = c.get("/en/profiles/")
	if strings.Contains(body, ">Ana<") || !strings.Contains(body, ">Bo<") {
		t.Error("deleted profile still listed, or the other one is gone")
	}
}

// A page elsewhere on the web cannot reach the local server through a domain
// name that points at 127.0.0.1 (DNS rebinding).
func TestLocalLoopbackOnly(t *testing.T) {
	e := newLocalEnv(t)
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/en/", nil)
	req.Host = "attacker.example:8642"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("foreign Host answered %d", resp.StatusCode)
	}
	req.Host = "localhost:8642"
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("localhost answered %d", resp.StatusCode)
	}
}
