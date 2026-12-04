package store

import (
	"context"
	"time"
)

// MinLearners is the smallest number of distinct learners an exam needs in the
// window before its usage counts for the "most popular" ranking. Below it the
// count is treated as zero, so a ranking can never point at one person.
const MinLearners = 5

// Popularity returns, per exam, the number of distinct learners who finished a
// lesson or started a simulation since the given time. Only aggregate counts
// leave the database: no user IDs, no per-person data. Exams below
// MinLearners are left out.
func (s *Store) Popularity(ctx context.Context, since time.Time) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT exam, COUNT(DISTINCT user_id) FROM (
			SELECT exam, user_id FROM lesson_progress WHERE done_at >= ?
			UNION ALL
			SELECT exam, user_id FROM attempts WHERE started_at >= ?
		) GROUP BY exam HAVING COUNT(DISTINCT user_id) >= ?`, since.Unix(), since.Unix(), MinLearners)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var exam string
		var n int
		if err := rows.Scan(&exam, &n); err != nil {
			return nil, err
		}
		out[exam] = n
	}
	return out, rows.Err()
}
