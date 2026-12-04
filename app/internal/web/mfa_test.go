package web

import (
	"context"
	"encoding/base32"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"opencertacademy.com/oca/internal/auth"
)

var (
	keyRe  = regexp.MustCompile(`class="secret"><code>([A-Z2-7 ]+)</code>`)
	codeRe = regexp.MustCompile(`<li><code>([A-Z2-7]{5}-[A-Z2-7]{5})</code></li>`)
)

const anaPW = "correct horse battery staple 9"

// enableTOTP turns two-step sign-in on for a signed-in client and returns the
// secret, the step used to confirm it and the recovery codes.
func enableTOTP(t *testing.T, c *client) ([]byte, int64, []string) {
	t.Helper()
	resp, body := c.post("/en/account/", "/en/account/2fa/setup/", url.Values{"current": {"wrong password!!"}})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("setup with wrong password: %d", resp.StatusCode)
	}
	resp, body = c.post("/en/account/", "/en/account/2fa/setup/", url.Values{"current": {anaPW}})
	m := keyRe.FindStringSubmatch(body)
	if resp.StatusCode != 200 || m == nil {
		t.Fatalf("setup: %d", resp.StatusCode)
	}
	if !strings.Contains(body, `href="otpauth://totp/OpenCert%20Academy:ana@example.com?`) {
		t.Fatal("otpauth link missing or sanitized")
	}
	if !strings.Contains(body, `<svg xmlns="http://www.w3.org/2000/svg"`) || !strings.Contains(body, `class="qr"`) {
		t.Fatal("QR code missing from the setup page")
	}
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ReplaceAll(m[1], " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	// The confirm form sits on the setup page, which a GET cannot show; reuse
	// the account page for the CSRF token (same cookie, same token).
	if resp, _ := c.post("/en/account/", "/en/account/2fa/enable/", url.Values{"code": {"000000"}}); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("wrong confirm code: %d", resp.StatusCode)
	}
	step := auth.TOTPStep(time.Now())
	resp, body = c.post("/en/account/", "/en/account/2fa/enable/", url.Values{"code": {auth.TOTPCode(secret, step)}})
	codes := codeRe.FindAllStringSubmatch(body, -1)
	if resp.StatusCode != 200 || len(codes) != 10 {
		t.Fatalf("enable: %d, %d codes", resp.StatusCode, len(codes))
	}
	var out []string
	for _, x := range codes {
		out = append(out, x[1])
	}
	return secret, step, out
}

func TestTwoStepSignIn(t *testing.T) {
	e := newEnv(t, true)
	ana := e.client()
	ana.signupAndVerify("ana@example.com", anaPW)
	ana.login("ana@example.com", anaPW)

	other := e.client() // signed in before TOTP: must lose its session
	other.login("ana@example.com", anaPW)

	secret, step, codes := enableTOTP(t, ana)
	if !strings.Contains(e.mail.last("ana@example.com"), "Two-step sign-in was just turned on") {
		t.Error("no notice mail")
	}
	if resp, _ := other.get("/en/account/"); !strings.HasSuffix(resp.Request.URL.Path, "/login/") {
		t.Error("older session survived enabling two-step sign-in")
	}

	// Password alone now leads to the code step, not to a session.
	b := e.client()
	resp := b.login("ana@example.com", anaPW)
	if !strings.HasSuffix(resp.Request.URL.Path, "/login/code/") {
		t.Fatalf("password step went to %s", resp.Request.URL.Path)
	}
	if resp, _ := b.get("/en/account/"); !strings.HasSuffix(resp.Request.URL.Path, "/login/") {
		t.Fatal("account reachable before the second step")
	}
	b.login("ana@example.com", anaPW)
	// The code used to confirm setup cannot be replayed.
	if resp, _ := b.post("/en/login/code/", "/en/login/code/", url.Values{"code": {auth.TOTPCode(secret, step)}}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replayed code: %d", resp.StatusCode)
	}
	resp, _ = b.post("/en/login/code/", "/en/login/code/", url.Values{"code": {auth.TOTPCode(secret, step+1)}})
	if resp.StatusCode != 200 || !strings.HasSuffix(resp.Request.URL.Path, "/account/") {
		t.Fatalf("right code: %d %s", resp.StatusCode, resp.Request.URL.Path)
	}

	// A recovery code works once.
	c := e.client()
	c.login("ana@example.com", anaPW)
	resp, _ = c.post("/en/login/code/", "/en/login/code/", url.Values{"code": {strings.ToLower(codes[0])}})
	if !strings.HasSuffix(resp.Request.URL.Path, "/account/") {
		t.Fatal("recovery code refused")
	}
	d := e.client()
	d.login("ana@example.com", anaPW)
	if resp, _ := d.post("/en/login/code/", "/en/login/code/", url.Values{"code": {codes[0]}}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatal("recovery code accepted twice")
	}

	// Without the cookie from the password step, the code page is closed.
	if resp, _ := e.client().get("/en/login/code/"); !strings.HasSuffix(resp.Request.URL.Path, "/login/") {
		t.Fatal("code page open without the password step")
	}

	// Turning it off needs the password and a second factor.
	if resp, _ := ana.post("/en/account/", "/en/account/2fa/disable/", url.Values{"current": {anaPW}, "code": {"123456"}}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatal("disabled with a wrong code")
	}
	if resp, _ := ana.post("/en/account/", "/en/account/2fa/disable/", url.Values{"current": {anaPW}, "code": {codes[1]}}); resp.StatusCode != 200 {
		t.Fatal("disable with recovery code failed")
	}
	u, _ := e.st.UserByEmail(context.Background(), "ana@example.com")
	if u.TOTPEnabled {
		t.Fatal("still on")
	}
}

func TestWrongCodesCountTowardsLockout(t *testing.T) {
	e := newEnv(t, true)
	ana := e.client()
	ana.signupAndVerify("ana@example.com", anaPW)
	ana.login("ana@example.com", anaPW)
	enableTOTP(t, ana)
	b := e.client()
	b.login("ana@example.com", anaPW)
	for i := 0; i < 5; i++ {
		b.post("/en/login/code/", "/en/login/code/", url.Values{"code": {"000000"}})
	}
	u, _ := e.st.UserByEmail(context.Background(), "ana@example.com")
	if !time.Now().Before(u.LockedUntil) {
		t.Fatalf("not locked after 5 wrong codes (failed=%d)", u.FailedLogins)
	}
}

func TestAdminReports(t *testing.T) {
	e := newEnv(t, true)
	bo := e.client()
	bo.signupAndVerify("bo@example.com", "another long passphrase 2")
	bo.login("bo@example.com", "another long passphrase 2")
	if resp, _ := bo.get("/en/admin/reports/"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("non-admin got %d", resp.StatusCode)
	}

	ana := e.client()
	ana.signupAndVerify("ana@example.com", anaPW)
	ana.login("ana@example.com", anaPW)
	if resp, _ := ana.get("/en/admin/reports/"); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("admin without two-step sign-in got %d", resp.StatusCode)
	}
	enableTOTP(t, ana)

	q := e.st // add a report the way the result page does
	if err := q.AddReport(context.Background(), "az900-q-0001", "en", 0, "Option B looks right too"); err != nil {
		t.Fatal(err)
	}
	resp, body := ana.get("/en/admin/reports/")
	if resp.StatusCode != 200 || !strings.Contains(body, "Option B looks right too") || !strings.Contains(body, "content/microsoft/az-900/en/questions/") {
		t.Fatalf("admin page: %d", resp.StatusCode)
	}
	if !strings.Contains(body, `href="/en/admin/reports/"`) {
		t.Error("admin link missing from the menu")
	}
	open, _ := e.st.OpenReports(context.Background())
	action := "/en/admin/reports/" + strconv.FormatInt(open[0].ID, 10) + "/resolve/"
	if resp, _ := ana.post("/en/admin/reports/", action, url.Values{"resolution": {"bogus"}}); resp.StatusCode != http.StatusBadRequest {
		t.Fatal("unknown resolution accepted")
	}
	if resp, _ := bo.post("/en/account/", action, url.Values{"resolution": {"fixed"}}); resp.StatusCode != http.StatusNotFound {
		t.Fatal("non-admin could resolve")
	}
	resp, body = ana.post("/en/admin/reports/", action, url.Values{"resolution": {"fixed"}, "note": {"reworded option B"}})
	if resp.StatusCode != 200 || !strings.Contains(body, "Report closed.") || !strings.Contains(body, "fixed: reworded option B") {
		t.Fatalf("resolve: %d", resp.StatusCode)
	}
}
