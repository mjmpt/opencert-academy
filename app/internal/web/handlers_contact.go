package web

import (
	"context"
	"fmt"
	"net/http"
	netmail "net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"opencertacademy.com/oca/internal/mail"
	"opencertacademy.com/oca/internal/store"
)

// Contact page: a public form. Every message is stored (see store.ContactTTL)
// and, when OCA_CONTACT_TO is set, also mailed to the team with Reply-To set
// to the sender.

// contactTopics are the choices of the topic list. The stored value is the
// key; the page shows the translated label. The topic sorts the inbox and
// goes into the mail subject so the team can filter on it.
var contactTopics = []string{"general", "bug", "content", "translation", "account", "privacy", "other"}

const (
	contactNameMax    = 100
	contactSubjectMax = 150
	contactMessageMin = 20
	contactMessageMax = 5000
)

type contactInput struct {
	Name, Email, Topic, Subject, Message string
}

func (s *Server) contactPage(r *http.Request, in contactInput) *Page {
	p := s.page(r, "contact.title")
	if in.Topic == "" {
		in.Topic = "general"
	}
	p.D["in"] = in
	p.D["topics"] = contactTopics
	return p
}

func (s *Server) contactForm(w http.ResponseWriter, r *http.Request) {
	var in contactInput
	if u := userFrom(r); u != nil {
		in.Email = u.Email
		in.Name = u.Name
	}
	if t := r.URL.Query().Get("topic"); validTopic(t) {
		in.Topic = t
	}
	p := s.contactPage(r, in)
	if r.URL.Query().Get("sent") == "1" {
		p.Flash = p.T("contact.sent")
		p.D["sent"] = true
	}
	s.render(w, http.StatusOK, "contact", p)
}

func validTopic(t string) bool {
	for _, k := range contactTopics {
		if k == t {
			return true
		}
	}
	return false
}

// oneLine trims s, turns line breaks and tabs into spaces and cuts it to max
// characters, for values that end up in a mail header or a single-line field.
func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

func (s *Server) contactSubmit(w http.ResponseWriter, r *http.Request) {
	in := contactInput{
		Name:    oneLine(r.PostFormValue("name"), contactNameMax),
		Email:   strings.TrimSpace(r.PostFormValue("email")),
		Topic:   r.PostFormValue("topic"),
		Subject: oneLine(r.PostFormValue("subject"), contactSubjectMax),
		Message: strings.TrimSpace(strings.ReplaceAll(r.PostFormValue("message"), "\r\n", "\n")),
	}
	// Honeypot: a field hidden from people. Bots that fill it get the normal
	// success page and nothing is stored.
	if r.PostFormValue("website") != "" {
		http.Redirect(w, r, "/"+langFrom(r)+"/contact/?sent=1", http.StatusSeeOther)
		return
	}
	// Counts every attempt, typos included, so the limit leaves room for a few.
	if !s.allow(w, r, "contact:"+s.clientKey(r), 10, time.Hour) {
		return
	}
	fail := func(key string) {
		p := s.contactPage(r, in)
		p.Error = p.T(key)
		s.render(w, http.StatusBadRequest, "contact", p)
	}
	if !validTopic(in.Topic) {
		in.Topic = "general"
	}
	if in.Name == "" || in.Email == "" || in.Subject == "" || in.Message == "" {
		fail("contact.err_fields")
		return
	}
	if a, err := netmail.ParseAddress(in.Email); err != nil || a.Address != in.Email || len(in.Email) > 254 {
		fail("contact.err_email")
		return
	}
	n := utf8.RuneCountInString(in.Message)
	if n < contactMessageMin {
		fail("contact.err_short")
		return
	}
	if n > contactMessageMax {
		fail("contact.err_long")
		return
	}
	var uid int64
	if u := userFrom(r); u != nil {
		uid = u.ID
	}
	lang := langFrom(r)
	id, err := s.st.AddContact(r.Context(), store.ContactMessage{
		Topic: in.Topic, Name: in.Name, Email: in.Email, Subject: in.Subject, Message: in.Message, Lang: lang,
	}, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if s.cfg.ContactTo != "" {
		msg := mail.Message{
			To:      s.cfg.ContactTo,
			ReplyTo: in.Email,
			Subject: fmt.Sprintf("[Contact %d] [%s] %s", id, in.Topic, in.Subject),
			Text: fmt.Sprintf("From: %s <%s>\nTopic: %s\nLanguage: %s\nSigned in: %t\n\n%s\n\n%s/en/admin/contact/\n",
				in.Name, in.Email, in.Topic, lang, uid > 0, in.Message, s.cfg.BaseURL),
		}
		// Sent in the background: the message is already stored, so a slow or
		// failing relay never blocks or loses it. WithoutCancel keeps the send
		// alive after the response is written; the timeout still bounds it.
		base := context.WithoutCancel(r.Context())
		go func() {
			ctx, cancel := context.WithTimeout(base, 30*time.Second)
			defer cancel()
			if err := s.mail.Send(ctx, msg); err != nil {
				s.log.Error("contact mail failed", "id", id, "err", err)
			}
		}()
	}
	http.Redirect(w, r, "/"+lang+"/contact/?sent=1", http.StatusSeeOther)
}

// ---- admin inbox ----

func (s *Server) adminContact(w http.ResponseWriter, r *http.Request) {
	list, err := s.st.OpenContacts(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := s.page(r, "admin.contact_title")
	if r.URL.Query().Get("done") == "1" {
		p.Flash = p.T("admin.contact_done")
	}
	p.D["open"] = list
	s.render(w, http.StatusOK, "admin_contact", p)
}

func (s *Server) adminContactHandled(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	if err := s.st.HandleContact(r.Context(), id); err != nil {
		if err == store.ErrNotFound {
			s.notFound(w, r)
			return
		}
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/"+langFrom(r)+"/admin/contact/?done=1", http.StatusSeeOther)
}
