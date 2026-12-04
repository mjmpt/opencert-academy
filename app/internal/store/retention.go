package store

import (
	"context"
	"time"
)

// Retention rules stated in the Privacy Notice. The maintenance job in the web
// package applies them about once an hour.
const (
	UnverifiedTTL  = 30 * 24 * time.Hour  // email never confirmed: account deleted
	InactiveAfter  = 730 * 24 * time.Hour // 24 months without use: warning email
	InactiveNotice = 30 * 24 * time.Hour  // deletion this long after the warning
	tokenGrace     = 24 * time.Hour       // used or expired one-time links kept this long
)

// migrationRetention is migration 6: when an account was last used, and when
// the inactivity warning went out (NULL when no warning is pending).
const migrationRetention = `ALTER TABLE users ADD COLUMN last_active_at INTEGER;
	ALTER TABLE users ADD COLUMN inactive_notice_at INTEGER;
	UPDATE users SET last_active_at = COALESCE((SELECT MAX(last_seen_at) FROM sessions WHERE sessions.user_id = users.id), created_at);
	CREATE INDEX users_last_active ON users(last_active_at);`

// MarkActive records use of the account and cancels a pending inactivity
// warning. Callers rate-limit it (sign-in, and session refresh every 10 minutes).
func (s *Store) MarkActive(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET last_active_at = ?, inactive_notice_at = NULL WHERE id = ?`, s.now().Unix(), userID)
	return err
}

// PurgeExpired deletes expired sessions and old one-time links.
func (s *Store) PurgeExpired(ctx context.Context) (sessions, tokens int64, err error) {
	now := s.now()
	r, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix())
	if err != nil {
		return 0, 0, err
	}
	sessions, _ = r.RowsAffected()
	r, err = s.db.ExecContext(ctx, `DELETE FROM tokens WHERE expires_at <= ? OR (used_at IS NOT NULL AND used_at <= ?)`,
		now.Add(-tokenGrace).Unix(), now.Add(-tokenGrace).Unix())
	if err != nil {
		return sessions, 0, err
	}
	tokens, _ = r.RowsAffected()
	return sessions, tokens, nil
}

// RetentionCandidate is an account a retention rule applies to.
type RetentionCandidate struct {
	ID    int64
	Email string
	Lang  string
}

func (s *Store) candidates(ctx context.Context, q string, args ...any) ([]RetentionCandidate, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RetentionCandidate
	for rows.Next() {
		var c RetentionCandidate
		if err := rows.Scan(&c.ID, &c.Email, &c.Lang); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UnverifiedExpired lists accounts whose email was never confirmed within UnverifiedTTL.
func (s *Store) UnverifiedExpired(ctx context.Context, limit int) ([]RetentionCandidate, error) {
	return s.candidates(ctx, `SELECT id, email, lang FROM users WHERE email_verified_at IS NULL AND created_at <= ? ORDER BY id LIMIT ?`,
		s.now().Add(-UnverifiedTTL).Unix(), limit)
}

// InactiveToWarn lists confirmed accounts unused for InactiveAfter with no warning sent yet.
func (s *Store) InactiveToWarn(ctx context.Context, limit int) ([]RetentionCandidate, error) {
	return s.candidates(ctx, `SELECT id, email, lang FROM users
		WHERE email_verified_at IS NOT NULL AND inactive_notice_at IS NULL AND COALESCE(last_active_at, created_at) <= ?
		ORDER BY id LIMIT ?`, s.now().Add(-InactiveAfter).Unix(), limit)
}

// MarkInactiveNotice records that the warning email went out.
func (s *Store) MarkInactiveNotice(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET inactive_notice_at = ? WHERE id = ? AND inactive_notice_at IS NULL`, s.now().Unix(), userID)
	return err
}

// InactiveToDelete lists accounts warned at least InactiveNotice ago and not used since.
func (s *Store) InactiveToDelete(ctx context.Context, limit int) ([]RetentionCandidate, error) {
	return s.candidates(ctx, `SELECT id, email, lang FROM users
		WHERE inactive_notice_at IS NOT NULL AND inactive_notice_at <= ? AND COALESCE(last_active_at, created_at) < inactive_notice_at
		ORDER BY id LIMIT ?`, s.now().Add(-InactiveNotice).Unix(), limit)
}
