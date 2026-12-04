package store

import (
	"context"
	"testing"
)

func TestLessonProgress(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	ana, _ := s.CreateUser(ctx, "ana@example.com", "h", "en")
	bob, _ := s.CreateUser(ctx, "bob@example.com", "h", "en")

	for _, id := range []string{"az900-l-1.1", "az900-l-1.2", "az900-l-1.1"} {
		if err := s.MarkLessonDone(ctx, ana.ID, "az-900", id); err != nil {
			t.Fatal(err)
		}
	}
	done, err := s.LessonsDone(ctx, ana.ID, "az-900")
	if err != nil {
		t.Fatal(err)
	}
	if len(done) != 2 || !done["az900-l-1.1"] || !done["az900-l-1.2"] {
		t.Errorf("done = %v", done)
	}
	if other, _ := s.LessonsDone(ctx, bob.ID, "az-900"); len(other) != 0 {
		t.Errorf("another user sees progress: %v", other)
	}
	if err := s.UnmarkLesson(ctx, ana.ID, "az-900", "az900-l-1.2"); err != nil {
		t.Fatal(err)
	}
	if done, _ := s.LessonsDone(ctx, ana.ID, "az-900"); len(done) != 1 {
		t.Errorf("after unmark: %v", done)
	}
	exp, err := s.Export(ctx, ana.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := exp["lessons_done"].([]Progress); !ok || len(p) != 1 {
		t.Errorf("export lessons_done = %#v", exp["lessons_done"])
	}
	// Deleting the account removes the progress too.
	if err := s.DeleteUser(ctx, ana.ID); err != nil {
		t.Fatal(err)
	}
	if done, _ := s.LessonsDone(ctx, ana.ID, "az-900"); len(done) != 0 {
		t.Errorf("progress left after delete: %v", done)
	}
}
