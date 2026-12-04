package web

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"opencertacademy.com/oca/internal/mail"
)

func contactVals(over map[string]string) url.Values {
	v := url.Values{
		"name":    {"Rita Admin"},
		"email":   {"rita@example.com"},
		"topic":   {"bug"},
		"subject": {"Timer stops"},
		"message": {"The exam timer stops when I switch tabs on Firefox."},
	}
	for k, x := range over {
		v.Set(k, x)
	}
	return v
}

// teamMail waits for the background send of a contact message.
func (e *env) teamMail(t *testing.T) *mail.Message {
	t.Helper()
	for i := 0; i < 100; i++ {
		e.mail.mu.Lock()
		for _, m := range e.mail.msgs {
			if m.To == "team@example.test" {
				e.mail.mu.Unlock()
				return &m
			}
		}
		e.mail.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	return nil
}

func TestContactPageOpenInPrivateMode(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	for _, l := range []string{"en", "pt-br", "ar"} {
		resp, body := c.get("/" + l + "/contact/")
		if resp.StatusCode != 200 {
			t.Fatalf("GET /%s/contact/ = %d", l, resp.StatusCode)
		}
		if !strings.Contains(body, `name="topic"`) || !strings.Contains(body, `value="privacy"`) {
			t.Errorf("%s: topic list missing", l)
		}
		if !strings.Contains(body, `href="/`+l+`/contact/"`) {
			t.Errorf("%s: no menu link to the contact page", l)
		}
	}
	if _, body := c.get("/en/contact/?topic=content"); !strings.Contains(body, `value="content" selected`) {
		t.Error("?topic=content should preselect the topic")
	}
}

func TestContactSubmit(t *testing.T) {
	e := newEnv(t, true)
	c := e.client()
	resp, body := c.post("/en/contact/", "/en/contact/", contactVals(map[string]string{"subject": "Timer\r\nBcc: x@evil.test"}))
	if resp.StatusCode != 200 || !strings.Contains(body, "Message sent") {
		t.Fatalf("submit: %d", resp.StatusCode)
	}
	list, err := e.st.OpenContacts(context.Background())
	if err != nil || len(list) != 1 {
		t.Fatalf("stored %d messages, err %v", len(list), err)
	}
	if got := list[0]; got.Topic != "bug" || got.Email != "rita@example.com" || got.Subject != "Timer Bcc: x@evil.test" || got.Lang != "en" {
		t.Errorf("stored %+v", got)
	}
	m := e.teamMail(t)
	if m == nil {
		t.Fatal("no mail to the team mailbox")
	}
	if m.ReplyTo != "rita@example.com" || strings.ContainsAny(m.Subject, "\r\n") || !strings.Contains(m.Subject, "[bug]") {
		t.Errorf("team mail: reply-to %q subject %q", m.ReplyTo, m.Subject)
	}
}

func TestContactValidation(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	cases := map[string]map[string]string{
		"Fill in every field":    {"name": "  "},
		"does not look right":    {"email": "rita@"},
		"too short":              {"message": "Broken."},
		"too long":               {"message": strings.Repeat("a", 5001)},
		"does not look right.  ": {"email": "Rita <rita@example.com>"},
	}
	for want, over := range cases {
		resp, body := c.post("/en/contact/", "/en/contact/", contactVals(over))
		if resp.StatusCode != 400 || !strings.Contains(body, strings.TrimSpace(want)) {
			t.Errorf("%v: %d, want 400 with %q", over, resp.StatusCode, want)
		}
		if !strings.Contains(body, `value="Timer stops"`) {
			t.Errorf("%v: form should keep what was typed", over)
		}
	}
	// Unknown topic falls back to general instead of failing.
	if resp, _ := c.post("/en/contact/", "/en/contact/", contactVals(map[string]string{"topic": "<x>"})); resp.StatusCode != 200 {
		t.Errorf("unknown topic: %d", resp.StatusCode)
	}
	list, _ := e.st.OpenContacts(context.Background())
	if len(list) != 1 || list[0].Topic != "general" {
		t.Errorf("want one stored message with topic general, got %+v", list)
	}
}

func TestContactHoneypot(t *testing.T) {
	e := newEnv(t, false)
	resp, body := e.client().post("/en/contact/", "/en/contact/", contactVals(map[string]string{"website": "http://spam.test"}))
	if resp.StatusCode != 200 || !strings.Contains(body, "Message sent") {
		t.Fatalf("honeypot: %d", resp.StatusCode)
	}
	if list, _ := e.st.OpenContacts(context.Background()); len(list) != 0 {
		t.Errorf("honeypot message was stored")
	}
}

func TestContactAdminIsHidden(t *testing.T) {
	e := newEnv(t, false)
	c := e.client()
	c.signupAndVerify("bo@example.com", "a long enough passphrase 1")
	c.login("bo@example.com", "a long enough passphrase 1")
	if resp, _ := c.get("/en/admin/contact/"); resp.StatusCode != 404 {
		t.Errorf("non-admin got %d on /admin/contact/", resp.StatusCode)
	}
}
