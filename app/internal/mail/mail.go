// Package mail sends transactional email through a relay (Amazon SES, Brevo or
// Postmark over SMTP with STARTTLS). In development, messages are written to an
// outbox folder instead, so links never end up in the server log.
package mail

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Message struct {
	To      string
	ReplyTo string // optional; the contact form sets the sender's address
	Subject string
	Text    string
}

type Mailer interface {
	Send(ctx context.Context, m Message) error
}

// validateHeaders rejects CR or LF in any value that ends up in a mail
// header, so a crafted address or subject cannot inject extra headers.
// Both senders call it; the outbox is checked too, not only SMTP.
func validateHeaders(from string, m Message) error {
	for _, v := range []string{from, m.To, m.ReplyTo, m.Subject} {
		if strings.ContainsAny(v, "\r\n") {
			return fmt.Errorf("mail: header injection attempt")
		}
	}
	return nil
}

// Outbox writes each message to Dir as a .eml file.
type Outbox struct{ Dir string }

func (o Outbox) Send(_ context.Context, m Message) error {
	if err := validateHeaders("dev@localhost", m); err != nil {
		return err
	}
	if err := os.MkdirAll(o.Dir, 0o700); err != nil {
		return err
	}
	b := make([]byte, 4)
	rand.Read(b)
	name := fmt.Sprintf("%s-%s.eml", time.Now().UTC().Format("20060102T150405"), hex.EncodeToString(b))
	return os.WriteFile(filepath.Join(o.Dir, name), build("dev@localhost", m), 0o600)
}

// SMTP sends through a relay on port 587 with STARTTLS required.
type SMTP struct {
	Host, Port, Username, Password, From string
}

func (s SMTP) Send(ctx context.Context, m Message) error {
	if err := validateHeaders(s.From, m); err != nil {
		return err
	}
	addr := net.JoinHostPort(s.Host, s.Port)
	d := net.Dialer{Timeout: 10 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); !ok {
		return fmt.Errorf("mail: relay does not offer STARTTLS")
	}
	if err := c.StartTLS(tlsConfig(s.Host)); err != nil {
		return err
	}
	if s.Username != "" {
		if err := c.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(s.From); err != nil {
		return err
	}
	if err := c.Rcpt(m.To); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(build(s.From, m)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func build(from string, m Message) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: OpenCert Academy <%s>\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", m.To)
	if m.ReplyTo != "" && !strings.ContainsAny(m.ReplyTo, "\r\n") {
		fmt.Fprintf(&b, "Reply-To: %s\r\n", m.ReplyTo)
	}
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", m.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(m.Text, "\n", "\r\n"))
	return []byte(b.String())
}
