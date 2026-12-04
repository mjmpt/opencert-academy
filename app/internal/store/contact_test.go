package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestContactLifecycle(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return now })

	m := ContactMessage{Topic: "bug", Name: "Rita", Email: "rita@example.com", Subject: "S", Message: "Body text", Lang: "en"}
	old, err := s.AddContact(ctx, m, 0)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(200 * 24 * time.Hour)
	second, err := s.AddContact(ctx, m, 0)
	if err != nil {
		t.Fatal(err)
	}
	if list, _ := s.OpenContacts(ctx); len(list) != 2 || list[0].ID != old {
		t.Fatalf("open list %+v", list)
	}
	if err := s.HandleContact(ctx, second); err != nil {
		t.Fatal(err)
	}
	if err := s.HandleContact(ctx, second); err != ErrNotFound {
		t.Errorf("second HandleContact: %v, want ErrNotFound", err)
	}
	if list, _ := s.OpenContacts(ctx); len(list) != 1 || list[0].ID != old {
		t.Errorf("after handling: %+v", list)
	}
	// 12 months after the first message only that one is purged.
	now = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(ContactTTL)
	if n, err := s.PurgeContacts(ctx); err != nil || n != 1 {
		t.Errorf("purge: %d %v, want 1", n, err)
	}
	if list, _ := s.OpenContacts(ctx); len(list) != 0 {
		t.Errorf("old message survived the purge: %+v", list)
	}
}
