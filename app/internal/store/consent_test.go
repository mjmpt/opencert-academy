package store

import (
	"context"
	"strings"
	"testing"
)

func testEvents(event string) []ConsentEvent {
	var out []ConsentEvent
	for _, d := range []string{DocTerms, DocPrivacy} {
		out = append(out, ConsentEvent{Event: event, Document: d, DocVersion: "2026-11-22", DocSHA256: strings.Repeat("a", 64),
			Lang: "en", IPHash: strings.Repeat("b", 64), UA: "Mozilla/5.0 test", Method: "signup-form", EmailHMAC: strings.Repeat("c", 64)})
	}
	return out
}

func TestConsentChainAndAccept(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "ana@example.com", "h", "en")
	if err := s.AcceptTerms(ctx, u.ID, "2026-11-22", testEvents(ConsentAccept)); err != nil {
		t.Fatal(err)
	}
	if err := s.AcceptTerms(ctx, u.ID, "2026-12-01", testEvents(ConsentReaccept)); err != nil {
		t.Fatal(err)
	}
	evs, err := s.ConsentEvents(ctx, u.ID)
	if err != nil || len(evs) != 4 {
		t.Fatalf("want 4 events, got %d (%v)", len(evs), err)
	}
	if evs[0].PrevHash != GenesisHash || evs[1].PrevHash != evs[0].RowHash || evs[3].Event != ConsentReaccept {
		t.Error("events are not chained in order")
	}
	if evs[0].Time().IsZero() {
		t.Errorf("accepted_at not RFC 3339: %q", evs[0].AcceptedAt)
	}
	u2, _ := s.UserByID(ctx, u.ID)
	if u2.TermsVersion != "2026-12-01" {
		t.Errorf("terms_version = %q", u2.TermsVersion)
	}
	rep, err := s.VerifyConsentChain(ctx)
	if err != nil || rep.Rows != 4 || len(rep.Breaks) != 0 || rep.Head != evs[3].RowHash {
		t.Fatalf("clean chain: %+v %v", rep, err)
	}
	// An invalid event is refused and leaves nothing behind.
	bad := testEvents(ConsentAccept)
	bad[1].Document = "cookies"
	if err := s.AcceptTerms(ctx, u.ID, "x", bad); err == nil {
		t.Error("unknown document accepted")
	}
	if rep, _ := s.VerifyConsentChain(ctx); rep.Rows != 4 {
		t.Errorf("failed transaction left %d rows", rep.Rows)
	}
}

func TestConsentTriggersBlockChanges(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "ana@example.com", "h", "en")
	s.AcceptTerms(ctx, u.ID, "2026-11-22", testEvents(ConsentAccept))
	for _, q := range []string{
		`DELETE FROM consent_events WHERE id = 1`,
		`UPDATE consent_events SET doc_version = '1999-01-01' WHERE id = 1`,
		`UPDATE consent_events SET email_hmac = 'x' WHERE id = 1`,
		`UPDATE consent_events SET user_id = NULL, ua = 'x' WHERE id = 1`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: err = %v, want append-only refusal", q, err)
		}
	}
	// Clearing user_id alone is the one change allowed (account deletion).
	if _, err := s.db.ExecContext(ctx, `UPDATE consent_events SET user_id = NULL WHERE id = 1`); err != nil {
		t.Errorf("clearing user_id refused: %v", err)
	}
	if rep, _ := s.VerifyConsentChain(ctx); len(rep.Breaks) != 0 {
		t.Errorf("clearing user_id broke the chain: %v", rep.Breaks)
	}
}

func TestConsentTamperDetected(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "ana@example.com", "h", "en")
	s.AcceptTerms(ctx, u.ID, "2026-11-22", testEvents(ConsentAccept))
	s.AcceptTerms(ctx, u.ID, "2026-12-01", testEvents(ConsentReaccept))
	// Someone with file access drops the trigger and edits a row.
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER consent_events_no_update`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE consent_events SET doc_version = '2026-01-01' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	rep, err := s.VerifyConsentChain(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var edited, trigger bool
	for _, b := range rep.Breaks {
		edited = edited || (b.ID == 2 && strings.Contains(b.Reason, "edited"))
		trigger = trigger || strings.Contains(b.Reason, "consent_events_no_update")
	}
	if !edited || !trigger {
		t.Errorf("tampering not reported: %v", rep.Breaks)
	}

	// Removing a middle row (after dropping the delete trigger) shows as a gap.
	s.db.ExecContext(ctx, `DROP TRIGGER consent_events_no_delete`)
	if _, err := s.db.ExecContext(ctx, `DELETE FROM consent_events WHERE id = 3`); err != nil {
		t.Fatal(err)
	}
	rep, _ = s.VerifyConsentChain(ctx)
	var gap bool
	for _, b := range rep.Breaks {
		gap = gap || (b.ID == 4 && strings.Contains(b.Reason, "prev_hash"))
	}
	if !gap {
		t.Errorf("removed row not reported: %v", rep.Breaks)
	}
}

func TestDeleteUserKeepsConsent(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "ana@example.com", "h", "en")
	s.AcceptTerms(ctx, u.ID, "2026-11-22", testEvents(ConsentAccept))
	w := testEvents(ConsentWithdraw)
	for i := range w {
		w[i].Method = "account-delete"
	}
	if err := s.DeleteUser(ctx, u.ID, w...); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserByID(ctx, u.ID); err != ErrNotFound {
		t.Fatal("user still there")
	}
	if evs, _ := s.ConsentEvents(ctx, u.ID); len(evs) != 0 {
		t.Error("consent rows still linked to the deleted user id")
	}
	evs, err := s.ConsentByEmailHMAC(ctx, strings.Repeat("c", 64))
	if err != nil || len(evs) != 4 || evs[3].Event != ConsentWithdraw || evs[0].UserID != 0 {
		t.Fatalf("consent rows after deletion: %d %v", len(evs), err)
	}
	if rep, _ := s.VerifyConsentChain(ctx); rep.Rows != 4 || len(rep.Breaks) != 0 {
		t.Errorf("chain after deletion: %+v", rep)
	}
}

func TestDeleteUserWithConsent(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "ana@example.com", "h", "en")
	s.AcceptTerms(ctx, u.ID, "2026-11-22", testEvents(ConsentAccept))
	s.AcceptTerms(ctx, u.ID, "2026-12-01", testEvents(ConsentReaccept))
	if err := s.DeleteUserWithConsent(ctx, u.ID, "retention-job", "", ""); err != nil {
		t.Fatal(err)
	}
	evs, _ := s.ConsentByEmailHMAC(ctx, strings.Repeat("c", 64))
	if len(evs) != 6 || evs[4].Event != ConsentWithdraw || evs[5].Method != "retention-job" || evs[4].Document != DocTerms {
		t.Fatalf("withdraw events: %+v", evs)
	}
	// A legacy account without consent rows is still deleted.
	old, _ := s.CreateUser(ctx, "old@example.com", "h", "en")
	if err := s.DeleteUserWithConsent(ctx, old.ID, "retention-job", "", ""); err != nil {
		t.Fatal(err)
	}
	if rep, _ := s.VerifyConsentChain(ctx); rep.Rows != 6 || len(rep.Breaks) != 0 {
		t.Errorf("chain: %+v", rep)
	}
}

func TestTruncateUA(t *testing.T) {
	long := strings.Repeat("é", 150) // 300 bytes
	got := TruncateUA(long)
	if len(got) > MaxConsentUA || !strings.HasPrefix(long, got) || len(got) < MaxConsentUA-1 {
		t.Errorf("TruncateUA: %d bytes", len(got))
	}
}
