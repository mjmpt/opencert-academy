package mail

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A CR or LF in a header value must be rejected by both senders, before
// anything is written or dialled.
func TestHeaderInjectionRejected(t *testing.T) {
	bad := []Message{
		{To: "a@example.com\r\nBcc: victim@example.com", Subject: "x", Text: "y"},
		{To: "a@example.com", ReplyTo: "a@example.com\nBcc: victim@example.com", Subject: "x", Text: "y"},
		{To: "a@example.com", Subject: "x\r\nBcc: victim@example.com", Text: "y"},
	}
	for i, m := range bad {
		out := Outbox{Dir: filepath.Join(t.TempDir(), "o")}
		if err := out.Send(context.Background(), m); err == nil {
			t.Errorf("case %d: outbox accepted a header injection", i)
		}
		smtp := SMTP{Host: "127.0.0.1", Port: "1", From: "noreply@example.com"}
		err := smtp.Send(context.Background(), m)
		if err == nil || !strings.Contains(err.Error(), "header injection") {
			t.Errorf("case %d: smtp error = %v, want header injection rejection", i, err)
		}
	}

	// A sender address with CR or LF is rejected too.
	smtp := SMTP{Host: "127.0.0.1", Port: "1", From: "noreply@example.com\r\nBcc: victim@example.com"}
	m := Message{To: "a@example.com", Subject: "x", Text: "y"}
	if err := smtp.Send(context.Background(), m); err == nil || !strings.Contains(err.Error(), "header injection") {
		t.Errorf("smtp with bad From: error = %v, want header injection rejection", err)
	}
}

func TestOutboxWritesCleanMessage(t *testing.T) {
	dir := t.TempDir()
	out := Outbox{Dir: dir}
	m := Message{To: "a@example.com", ReplyTo: "b@example.com", Subject: "Hello", Text: "Body line"}
	if err := out.Send(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(dir)
	if err != nil || len(ents) != 1 {
		t.Fatalf("outbox entries = %v, err = %v", ents, err)
	}
	b, err := os.ReadFile(filepath.Join(dir, ents[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "To: a@example.com") || !strings.Contains(string(b), "Subject: Hello") {
		t.Errorf("written message missing headers:\n%s", b)
	}
	if info, err := ents[0].Info(); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("outbox file mode = %v, err = %v, want 0600", info.Mode(), err)
	}
}
