package store

import (
	"context"
	"time"
)

// MarkLessonDone records that a user finished a lesson. Marking it again keeps
// the first date.
func (s *Store) MarkLessonDone(ctx context.Context, userID int64, exam, lessonID string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO lesson_progress (user_id, exam, lesson_id, done_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		userID, exam, lessonID, s.now().Unix())
	return err
}

// UnmarkLesson removes the done mark from a lesson.
func (s *Store) UnmarkLesson(ctx context.Context, userID int64, exam, lessonID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM lesson_progress WHERE user_id = ? AND exam = ? AND lesson_id = ?`, userID, exam, lessonID)
	return err
}

// LessonsDone returns the lesson IDs a user marked as done for one exam.
func (s *Store) LessonsDone(ctx context.Context, userID int64, exam string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT lesson_id FROM lesson_progress WHERE user_id = ? AND exam = ?`, userID, exam)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// Progress is one done mark, for the data export.
type Progress struct {
	Exam   string    `json:"exam"`
	Lesson string    `json:"lesson"`
	DoneAt time.Time `json:"done_at"`
}

// AllProgress lists every done mark of a user, oldest first.
func (s *Store) AllProgress(ctx context.Context, userID int64) ([]Progress, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT exam, lesson_id, done_at FROM lesson_progress WHERE user_id = ? ORDER BY done_at, lesson_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Progress
	for rows.Next() {
		var p Progress
		var at int64
		if err := rows.Scan(&p.Exam, &p.Lesson, &at); err != nil {
			return nil, err
		}
		p.DoneAt = time.Unix(at, 0).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}
