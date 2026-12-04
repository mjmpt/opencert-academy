package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestUsersAndUniqueEmail(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, err := s.CreateUser(ctx, "ana@example.com", "h", "pt-br")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateUser(ctx, "ANA@example.com", "h", "en"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate email (case-insensitive) should fail, got %v", err)
	}
	got, err := s.UserByEmail(ctx, "Ana@Example.com")
	if err != nil || got.ID != u.ID {
		t.Fatalf("lookup by email failed: %v", err)
	}
}

func TestSessionsRevokedOnPasswordChange(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	t1, _ := s.CreateSession(ctx, u.ID, "ua1")
	t2, _ := s.CreateSession(ctx, u.ID, "ua2")
	if _, _, err := s.SessionUser(ctx, t1); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassword(ctx, u.ID, "h2"); err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{t1, t2} {
		if _, _, err := s.SessionUser(ctx, tok); !errors.Is(err, ErrNotFound) {
			t.Fatalf("session should be revoked, got %v", err)
		}
	}
}

func TestSessionExpiry(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	now := time.Now()
	s.SetClock(func() time.Time { return now })
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	tok, _ := s.CreateSession(ctx, u.ID, "")
	s.SetClock(func() time.Time { return now.Add(SessionTTL + time.Second) })
	if _, _, err := s.SessionUser(ctx, tok); !errors.Is(err, ErrNotFound) {
		t.Fatal("expired session accepted")
	}
}

func TestSessionOwnedDeletion(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	a, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	b, _ := s.CreateUser(ctx, "b@example.com", "h", "en")
	tok, _ := s.CreateSession(ctx, a.ID, "")
	// B cannot end A's session even with its hash.
	s.DeleteSessionByHash(ctx, b.ID, HashToken(tok))
	if _, _, err := s.SessionUser(ctx, tok); err != nil {
		t.Fatal("another user ended the session")
	}
}

func TestTokensSingleUseAndExpiring(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	now := time.Now()
	s.SetClock(func() time.Time { return now })
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")

	tok, _ := s.CreateToken(ctx, u.ID, PurposeReset, time.Hour)
	if _, err := s.ConsumeToken(ctx, tok, PurposeVerify); err == nil {
		t.Fatal("token accepted for the wrong purpose")
	}
	if id, err := s.ConsumeToken(ctx, tok, PurposeReset); err != nil || id != u.ID {
		t.Fatalf("valid token rejected: %v", err)
	}
	if _, err := s.ConsumeToken(ctx, tok, PurposeReset); err == nil {
		t.Fatal("token used twice")
	}

	old, _ := s.CreateToken(ctx, u.ID, PurposeReset, time.Hour)
	newer, _ := s.CreateToken(ctx, u.ID, PurposeReset, time.Hour)
	if _, err := s.ConsumeToken(ctx, old, PurposeReset); err == nil {
		t.Fatal("older token still valid after a new one was issued")
	}
	s.SetClock(func() time.Time { return now.Add(2 * time.Hour) })
	if _, err := s.ConsumeToken(ctx, newer, PurposeReset); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestLockout(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	for i := 0; i < 5; i++ {
		s.RecordFailedLogin(ctx, u.ID)
	}
	got, _ := s.UserByID(ctx, u.ID)
	if !got.LockedUntil.After(time.Now()) {
		t.Fatal("five failures should lock the account")
	}
	s.ResetFailedLogins(ctx, u.ID)
	got, _ = s.UserByID(ctx, u.ID)
	if got.FailedLogins != 0 || got.LockedUntil.After(time.Now()) {
		t.Fatal("reset did not clear the lock")
	}
}

func TestAttemptsBelongToTheirUser(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	a, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	b, _ := s.CreateUser(ctx, "b@example.com", "h", "en")
	att, err := s.CreateAttempt(ctx, a.ID, "az-900", "en", []string{"q1", "q2"}, 10, ModeExam)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Attempt(ctx, b.ID, att.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("user B read user A's attempt")
	}
	s.FinishAttempt(ctx, b.ID, att.ID, map[string][]string{"q1": {"a"}}, 1, nil)
	got, _ := s.Attempt(ctx, a.ID, att.ID)
	if got.Finished() {
		t.Fatal("user B finished user A's attempt")
	}
	if err := s.FinishAttempt(ctx, a.ID, att.ID, map[string][]string{"q1": {"a"}}, 1, []int{}); err != nil {
		t.Fatal(err)
	}
	// A second submit does not overwrite the first.
	s.FinishAttempt(ctx, a.ID, att.ID, map[string][]string{"q1": {"b"}}, 0, []int{})
	got, _ = s.Attempt(ctx, a.ID, att.ID)
	if !got.Finished() || got.Correct != 1 || got.Answers["q1"][0] != "a" {
		t.Fatalf("finish was overwritten: %+v", got)
	}
}

func TestDeleteUserCascades(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	tok, _ := s.CreateSession(ctx, u.ID, "")
	att, _ := s.CreateAttempt(ctx, u.ID, "az-900", "en", []string{"q1"}, 5, ModeExam)
	s.AddReport(ctx, "q1", "en", u.ID, "typo")
	if err := s.DeleteUser(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SessionUser(ctx, tok); err == nil {
		t.Error("session survived account deletion")
	}
	if _, err := s.Attempt(ctx, u.ID, att.ID); err == nil {
		t.Error("attempt survived account deletion")
	}
	reports, _ := s.OpenReports(ctx)
	if len(reports) != 1 {
		t.Error("problem reports should stay, unlinked from the user")
	}
}

func TestExport(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "a@example.com", "secret-hash", "en")
	s.CreateAttempt(ctx, u.ID, "az-900", "en", []string{"q1"}, 5, ModeExam)
	data, err := s.Export(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	acct := data["account"].(map[string]any)
	if acct["email"] != "a@example.com" {
		t.Error("export lacks the email")
	}
	if _, ok := acct["password_hash"]; ok {
		t.Error("export must not include the password hash")
	}
	if len(data["simulations"].([]map[string]any)) != 1 {
		t.Error("export lacks the simulation")
	}
}
