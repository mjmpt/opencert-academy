package store

import (
	"context"
	"testing"
	"time"
)

func TestRetentionRules(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return now })

	// Three accounts created at the same time; two confirm their address.
	unverified, _ := s.CreateUser(ctx, "u@example.com", "h", "en")
	idle, _ := s.CreateUser(ctx, "idle@example.com", "h", "pt-br")
	back, _ := s.CreateUser(ctx, "back@example.com", "h", "es")
	s.MarkVerified(ctx, idle.ID)
	s.MarkVerified(ctx, back.ID)
	s.AcceptTerms(ctx, idle.ID, "2026-11-22", testEvents(ConsentAccept))
	s.MarkActive(ctx, idle.ID)
	s.MarkActive(ctx, back.ID)
	tok, _ := s.CreateSession(ctx, back.ID, "ua")

	ids := func(list []RetentionCandidate, err error) map[int64]bool {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		m := map[int64]bool{}
		for _, c := range list {
			m[c.ID] = true
		}
		return m
	}

	// Day 29: nothing is due yet.
	now = now.Add(29 * 24 * time.Hour)
	if got := ids(s.UnverifiedExpired(ctx, 10)); len(got) != 0 {
		t.Errorf("day 29 unverified: %v", got)
	}
	// Day 31: the unconfirmed account is due, the confirmed ones are not.
	now = now.Add(2 * 24 * time.Hour)
	if got := ids(s.UnverifiedExpired(ctx, 10)); !got[unverified.ID] || len(got) != 1 {
		t.Errorf("day 31 unverified: %v", got)
	}
	// The session expired long ago (30 days): purge removes it.
	if n, _, err := s.PurgeExpired(ctx); err != nil || n != 1 {
		t.Errorf("purge sessions = %d, %v", n, err)
	}
	if _, _, err := s.SessionUser(ctx, tok); err != ErrNotFound {
		t.Errorf("purged session still resolves: %v", err)
	}

	// 24 months later both confirmed accounts are warned.
	now = now.Add(InactiveAfter)
	warn := ids(s.InactiveToWarn(ctx, 10))
	if !warn[idle.ID] || !warn[back.ID] || warn[unverified.ID] {
		t.Fatalf("warn list: %v", warn)
	}
	for id := range warn {
		s.MarkInactiveNotice(ctx, id)
	}
	if got := ids(s.InactiveToWarn(ctx, 10)); len(got) != 0 {
		t.Errorf("warned twice: %v", got)
	}

	// One of them signs in during the notice period: the warning is cancelled.
	now = now.Add(10 * 24 * time.Hour)
	if _, err := s.CreateSession(ctx, back.ID, "ua"); err != nil {
		t.Fatal(err)
	}
	// 30 days after the warning only the idle account is due for deletion.
	now = now.Add(21 * 24 * time.Hour)
	del := ids(s.InactiveToDelete(ctx, 10))
	if !del[idle.ID] || del[back.ID] || len(del) != 1 {
		t.Fatalf("delete list: %v", del)
	}
	if err := s.DeleteUserWithConsent(ctx, idle.ID, "retention-inactive", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserByID(ctx, idle.ID); err != ErrNotFound {
		t.Errorf("idle account still there: %v", err)
	}
	rep, err := s.VerifyConsentChain(ctx)
	if err != nil || len(rep.Breaks) != 0 || rep.Rows != 4 { // 2 accepts + 2 withdrawals
		t.Errorf("chain after retention delete: %+v, %v", rep, err)
	}
}
