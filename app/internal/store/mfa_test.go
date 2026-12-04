package store

import (
	"context"
	"errors"
	"testing"
)

func TestTOTPLifecycle(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")

	if _, _, err := s.TOTPSecret(ctx, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("secret before setup:", err)
	}
	if err := s.EnableTOTP(ctx, u.ID, nil); !errors.Is(err, ErrNotFound) {
		t.Fatal("enabled without a pending secret")
	}
	if err := s.SetPendingTOTP(ctx, u.ID, []byte("sealed")); err != nil {
		t.Fatal(err)
	}
	if err := s.EnableTOTP(ctx, u.ID, []string{"h1", "h2"}); err != nil {
		t.Fatal(err)
	}
	if u2, _ := s.UserByID(ctx, u.ID); !u2.TOTPEnabled {
		t.Fatal("not enabled")
	}
	if err := s.SetPendingTOTP(ctx, u.ID, []byte("other")); !errors.Is(err, ErrNotFound) {
		t.Fatal("active secret replaced by a new setup")
	}

	// A time step can be used once, and never an older one.
	if err := s.UseTOTPStep(ctx, u.ID, 100); err != nil {
		t.Fatal(err)
	}
	if err := s.UseTOTPStep(ctx, u.ID, 100); !errors.Is(err, ErrNotFound) {
		t.Fatal("replayed step accepted")
	}
	if err := s.UseTOTPStep(ctx, u.ID, 99); !errors.Is(err, ErrNotFound) {
		t.Fatal("older step accepted")
	}

	if err := s.UseRecoveryCode(ctx, u.ID, "h1"); err != nil {
		t.Fatal(err)
	}
	if err := s.UseRecoveryCode(ctx, u.ID, "h1"); !errors.Is(err, ErrNotFound) {
		t.Fatal("recovery code used twice")
	}
	if n, _ := s.RecoveryCodesLeft(ctx, u.ID); n != 1 {
		t.Fatalf("codes left = %d", n)
	}

	if err := s.DisableTOTP(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if u3, _ := s.UserByID(ctx, u.ID); u3.TOTPEnabled {
		t.Fatal("still enabled")
	}
	if n, _ := s.RecoveryCodesLeft(ctx, u.ID); n != 0 {
		t.Fatal("recovery codes kept after disable")
	}
}

func TestPeekTokenDoesNotConsume(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	tok, _ := s.CreateToken(ctx, u.ID, PurposeMFA, 0)
	if _, err := s.PeekToken(ctx, tok, PurposeMFA); !errors.Is(err, ErrNotFound) {
		t.Fatal("expired token peeked")
	}
	tok, _ = s.CreateToken(ctx, u.ID, PurposeMFA, 60_000_000_000)
	for i := 0; i < 2; i++ {
		if id, err := s.PeekToken(ctx, tok, PurposeMFA); err != nil || id != u.ID {
			t.Fatal("peek", i, err)
		}
	}
	if _, err := s.ConsumeToken(ctx, tok, PurposeMFA); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PeekToken(ctx, tok, PurposeMFA); !errors.Is(err, ErrNotFound) {
		t.Fatal("used token peeked")
	}
}

func TestResolveReport(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "admin@example.com", "h", "en")
	s.AddReport(ctx, "q-1", "en", 0, "typo")
	open, _ := s.OpenReports(ctx)
	if len(open) != 1 {
		t.Fatal("report not listed")
	}
	if err := s.ResolveReport(ctx, open[0].ID, u.ID, "fixed"); err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveReport(ctx, open[0].ID, u.ID, "again"); !errors.Is(err, ErrNotFound) {
		t.Fatal("resolved twice")
	}
	if o, _ := s.OpenReports(ctx); len(o) != 0 {
		t.Fatal("still open")
	}
	done, _ := s.RecentResolved(ctx, 10)
	if len(done) != 1 || done[0].Resolution != "fixed" {
		t.Fatalf("resolved list: %+v", done)
	}
}
