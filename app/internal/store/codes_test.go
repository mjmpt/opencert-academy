package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestResetCodes(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	u, _ := s.CreateUser(ctx, "a@example.com", "h", "en")
	if err := s.UseResetCode(ctx, u.ID, "x"); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("no code stored: %v", err)
	}
	s.SetResetCode(ctx, u.ID, "old", time.Hour)
	s.SetResetCode(ctx, u.ID, "good", time.Hour)
	if err := s.UseResetCode(ctx, u.ID, "old"); !errors.Is(err, ErrCodeInvalid) {
		t.Error("an older code still works")
	}
	if err := s.UseResetCode(ctx, u.ID, "good"); err != nil {
		t.Fatalf("right code refused: %v", err)
	}
	if err := s.UseResetCode(ctx, u.ID, "good"); !errors.Is(err, ErrCodeInvalid) {
		t.Error("code worked twice")
	}

	// Wrong guesses end the code, even if the right one comes later.
	s.SetResetCode(ctx, u.ID, "good", time.Hour)
	for i := 0; i < MaxResetTries; i++ {
		s.UseResetCode(ctx, u.ID, "bad")
	}
	if err := s.UseResetCode(ctx, u.ID, "good"); !errors.Is(err, ErrCodeInvalid) {
		t.Error("code survived the try limit")
	}

	// Expiry.
	now := time.Now()
	s.SetClock(func() time.Time { return now })
	s.SetResetCode(ctx, u.ID, "good", time.Minute)
	s.SetClock(func() time.Time { return now.Add(2 * time.Minute) })
	if err := s.UseResetCode(ctx, u.ID, "good"); !errors.Is(err, ErrCodeInvalid) {
		t.Error("expired code accepted")
	}
}

func TestPopularityThreshold(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	for i := 0; i < MinLearners; i++ {
		u, _ := s.CreateUser(ctx, fmt.Sprintf("u%d@example.com", i), "h", "en")
		s.MarkLessonDone(ctx, u.ID, "az-900", "l1")
		s.MarkLessonDone(ctx, u.ID, "az-900", "l2") // counted once per learner
		if i < 2 {
			s.CreateAttempt(ctx, u.ID, "clf-c02", "en", []string{"q"}, 5, ModeLearn)
		}
	}
	got, err := s.Popularity(ctx, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if got["az-900"] != MinLearners {
		t.Errorf("az-900 = %d, want %d", got["az-900"], MinLearners)
	}
	if _, ok := got["clf-c02"]; ok {
		t.Error("an exam below the learner minimum was counted")
	}
	a, _ := s.ListAttempts(ctx, 1, 1)
	if len(a) == 1 && !a[0].Learning() {
		t.Error("attempt mode not stored")
	}
}
