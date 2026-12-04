package store

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"time"
)

// MaxResetTries is how many wrong codes end a reset code. The user then asks
// for a new one, which the rate limits slow down.
const MaxResetTries = 5

// ErrCodeInvalid covers every failed code check: unknown, wrong, expired or
// out of tries. Callers show one message for all of them.
var ErrCodeInvalid = errors.New("reset code invalid")

// SetResetCode stores the keyed hash of a new reset code for a user,
// replacing any earlier one, so only the newest code works.
func (s *Store) SetResetCode(ctx context.Context, userID int64, codeHash string, ttl time.Duration) error {
	now := s.now()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO reset_codes (user_id, code_hash, created_at, expires_at, tries) VALUES (?, ?, ?, ?, 0)
		ON CONFLICT(user_id) DO UPDATE SET code_hash = excluded.code_hash, created_at = excluded.created_at, expires_at = excluded.expires_at, tries = 0`,
		userID, codeHash, now.Unix(), now.Add(ttl).Unix())
	return err
}

// UseResetCode checks a code hash for a user. A right code is deleted (single
// use). A wrong code counts a try; the code is deleted after MaxResetTries.
func (s *Store) UseResetCode(ctx context.Context, userID int64, codeHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var want string
	var expires int64
	var tries int
	err = tx.QueryRowContext(ctx, `SELECT code_hash, expires_at, tries FROM reset_codes WHERE user_id = ?`, userID).Scan(&want, &expires, &tries)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCodeInvalid
	} else if err != nil {
		return err
	}
	if s.now().Unix() >= expires || tries >= MaxResetTries {
		if _, err := tx.ExecContext(ctx, `DELETE FROM reset_codes WHERE user_id = ?`, userID); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return ErrCodeInvalid
	}
	if subtle.ConstantTimeCompare([]byte(want), []byte(codeHash)) != 1 {
		q := `UPDATE reset_codes SET tries = tries + 1 WHERE user_id = ?`
		if tries+1 >= MaxResetTries {
			q = `DELETE FROM reset_codes WHERE user_id = ?`
		}
		if _, err := tx.ExecContext(ctx, q, userID); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return ErrCodeInvalid
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM reset_codes WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// PurgeResetCodes deletes expired codes (run by the hourly maintenance job).
func (s *Store) PurgeResetCodes(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM reset_codes WHERE expires_at <= ?`, s.now().Unix())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
