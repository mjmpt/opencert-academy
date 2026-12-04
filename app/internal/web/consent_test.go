package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/store"
)

// Sign-up writes one consent event per document, with the hash of the exact
// Markdown served, and never the raw IP address.
func TestSignupRecordsConsent(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	_, page := c.get("/en/signup/")
	for _, want := range []string{`data-consent-submit`, `name="terms"`, `name="age"`, "not real exam questions"} {
		if !strings.Contains(page, want) {
			t.Errorf("sign-up page lacks %q", want)
		}
	}
	c.signupAndVerify("ana@example.com", "a long enough passphrase 1")
	u, err := e.st.UserByEmail(t.Context(), "ana@example.com")
	if err != nil {
		t.Fatal(err)
	}
	evs, err := e.st.ConsentEvents(t.Context(), u.ID)
	if err != nil || len(evs) != 2 {
		t.Fatalf("want 2 consent events, got %d (%v)", len(evs), err)
	}
	docs := map[string]bool{}
	for _, ev := range evs {
		docs[ev.Document] = true
		if ev.Event != store.ConsentAccept || ev.Method != "signup-form" || ev.DocVersion != TermsVersion || len(ev.DocSHA256) != 64 || ev.Lang != "en" {
			t.Errorf("event: %+v", ev)
		}
		if strings.Contains(ev.IPHash, "127.0.0.1") || len(ev.IPHash) != 64 || len(ev.EmailHMAC) != 64 {
			t.Errorf("ip/email not stored as keyed hashes: %+v", ev)
		}
	}
	if !docs["terms"] || !docs["privacy"] {
		t.Errorf("documents: %v", docs)
	}
	if rep, _ := e.st.VerifyConsentChain(t.Context()); rep.Rows != 2 || len(rep.Breaks) != 0 {
		t.Errorf("chain: %+v", rep)
	}

	// Account page lists the agreements; the export holds the events.
	c.login("ana@example.com", "a long enough passphrase 1")
	if _, body := c.get("/en/account/"); !strings.Contains(body, "Agreements accepted") || !strings.Contains(body, TermsVersion) {
		t.Error("account page lacks the agreements list")
	}
	_, data := c.get("/en/account/export/")
	var exp map[string]any
	json.Unmarshal([]byte(data), &exp)
	if evs, _ := exp["consent_events"].([]any); len(evs) != 2 {
		t.Errorf("export consent_events: %v", exp["consent_events"])
	}

	// Deleting the account keeps the rows, unlinked, with withdraw events.
	resp, _ := c.post("/en/account/", "/en/account/delete/", url.Values{"confirm": {"DELETE"}, "current": {"a long enough passphrase 1"}})
	if resp.StatusCode != 200 {
		t.Fatalf("delete: %d", resp.StatusCode)
	}
	rest, _ := e.st.ConsentByEmailHMAC(t.Context(), evs[0].EmailHMAC)
	if len(rest) != 4 || rest[3].Event != store.ConsentWithdraw || rest[0].UserID != 0 {
		t.Errorf("after deletion: %+v", rest)
	}
}

// A POST without acceptance is refused and creates no account.
func TestSignupWithoutAcceptance(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	resp, body := c.post("/en/signup/", "/en/signup/", url.Values{"email": {"ana@example.com"}, "password": {"a long enough passphrase 1"}, "age": {"yes"}, "terms": {"no"}})
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "accept the Terms of Use and the Privacy Notice") {
		t.Errorf("sign-up without acceptance: %d", resp.StatusCode)
	}
	if _, err := e.st.UserByEmail(t.Context(), "ana@example.com"); err == nil {
		t.Error("account created without acceptance")
	}
}

// A user on an older terms version must accept again; only the legal pages,
// export, deletion and sign-out stay open until then.
func TestReacceptance(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	c.signupAndVerify("ana@example.com", "a long enough passphrase 1")
	u, _ := e.st.UserByEmail(t.Context(), "ana@example.com")
	// Pretend the account accepted an older version.
	if err := e.st.AcceptTerms(t.Context(), u.ID, "2026-01-01", nil); err != nil {
		t.Fatal(err)
	}
	c.login("ana@example.com", "a long enough passphrase 1")
	c.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, _ := c.get("/en/exams/az-900/")
	if resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "/en/terms/accept/") {
		t.Fatalf("old terms not gated: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	for _, p := range []string{"/en/terms/", "/en/privacy/", "/en/account/export/", "/en/terms/accept/"} {
		if resp, _ := c.get(p); resp.StatusCode != 200 {
			t.Errorf("GET %s = %d while re-acceptance is pending", p, resp.StatusCode)
		}
	}
	c.c.CheckRedirect = nil
	if resp, _ := c.post("/en/terms/accept/", "/en/terms/accept/", url.Values{"next": {"/en/exams/az-900/"}}); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("re-acceptance without the box: %d", resp.StatusCode)
	}
	resp, _ = c.post("/en/terms/accept/", "/en/terms/accept/", url.Values{"accept": {"yes"}, "next": {"/en/exams/az-900/"}})
	if resp.StatusCode != 200 || resp.Request.URL.Path != "/en/exams/az-900/" {
		t.Fatalf("after re-acceptance: %d %s", resp.StatusCode, resp.Request.URL.Path)
	}
	evs, _ := e.st.ConsentEvents(t.Context(), u.ID)
	if len(evs) != 4 || evs[3].Event != store.ConsentReaccept || evs[3].Method != "reaccept-form" {
		t.Errorf("reaccept events: %+v", evs)
	}
}
