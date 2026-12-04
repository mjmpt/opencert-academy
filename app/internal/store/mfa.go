package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---- two-step sign-in (TOTP) ----
// The secret is stored sealed (AES-GCM, key derived from the server secret by
// the web layer); this package only keeps the bytes.

// SetPendingTOTP stores a new sealed secret that is not active yet. Setting it
// again replaces an unfinished setup. It fails if TOTP is already on.
func (s *Store) SetPendingTOTP(ctx context.Context, userID int64, sealed []byte) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE users SET totp_secret = ?, totp_last_step = 0 WHERE id = ? AND totp_enabled_at IS NULL`, sealed, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// TOTPSecret returns the sealed secret and the last accepted time step.
func (s *Store) TOTPSecret(ctx context.Context, userID int64) (sealed []byte, lastStep int64, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT totp_secret, totp_last_step FROM users WHERE id = ?`, userID).Scan(&sealed, &lastStep)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, ErrNotFound
	}
	if err == nil && len(sealed) == 0 {
		return nil, 0, ErrNotFound
	}
	return sealed, lastStep, err
}

// UseTOTPStep records an accepted code's time step. It fails when that step or
// a later one was already used, so a code cannot be replayed.
func (s *Store) UseTOTPStep(ctx context.Context, userID, step int64) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE users SET totp_last_step = ? WHERE id = ? AND totp_last_step < ?`, step, userID, step)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// EnableTOTP switches TOTP on and replaces the recovery codes with new hashes.
func (s *Store) EnableTOTP(ctx context.Context, userID int64, codeHashes []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx,
		`UPDATE users SET totp_enabled_at = ? WHERE id = ? AND totp_secret IS NOT NULL AND totp_enabled_at IS NULL`, s.now().Unix(), userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := replaceCodes(ctx, tx, userID, codeHashes); err != nil {
		return err
	}
	return tx.Commit()
}

// ReplaceRecoveryCodes swaps all recovery codes for new ones.
func (s *Store) ReplaceRecoveryCodes(ctx context.Context, userID int64, codeHashes []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := replaceCodes(ctx, tx, userID, codeHashes); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceCodes(ctx context.Context, tx *sql.Tx, userID int64, codeHashes []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id = ?`, userID); err != nil {
		return err
	}
	for _, h := range codeHashes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery_codes (user_id, code_hash) VALUES (?, ?)`, userID, h); err != nil {
			return err
		}
	}
	return nil
}

// DisableTOTP switches TOTP off and drops the secret and the recovery codes.
func (s *Store) DisableTOTP(ctx context.Context, userID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET totp_secret = NULL, totp_enabled_at = NULL, totp_last_step = 0 WHERE id = ?`, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// UseRecoveryCode marks one unused recovery code as used.
func (s *Store) UseRecoveryCode(ctx context.Context, userID int64, codeHash string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE recovery_codes SET used_at = ? WHERE user_id = ? AND code_hash = ? AND used_at IS NULL`, s.now().Unix(), userID, codeHash)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteOtherSessions ends every session of the user except the one given.
func (s *Store) DeleteOtherSessions(ctx context.Context, userID int64, keepHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND id_hash != ?`, userID, keepHash)
	return err
}

// RecoveryCodesLeft counts unused recovery codes.
func (s *Store) RecoveryCodesLeft(ctx context.Context, userID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM recovery_codes WHERE user_id = ? AND used_at IS NULL`, userID).Scan(&n)
	return n, err
}

// ---- report handling (admin) ----

// ReportDetail is a report as the admin view shows it. The reporter is not
// included: reviewers do not need to know who sent it.
type ReportDetail struct {
	Report
	ResolvedAt time.Time
	Resolution string
}

// ResolveReport closes an open report with a short note.
func (s *Store) ResolveReport(ctx context.Context, id, adminID int64, note string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE reports SET resolved_at = ?, resolved_by = ?, resolution = ? WHERE id = ? AND resolved_at IS NULL`,
		s.now().Unix(), adminID, note, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// RecentResolved lists the latest resolved reports, newest first.
func (s *Store) RecentResolved(ctx context.Context, limit int) ([]ReportDetail, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, item_id, lang, message, created_at, resolved_at, resolution FROM reports
		 WHERE resolved_at IS NOT NULL ORDER BY resolved_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReportDetail
	for rows.Next() {
		var r ReportDetail
		var c, res int64
		if err := rows.Scan(&r.ID, &r.ItemID, &r.Lang, &r.Message, &c, &res, &r.Resolution); err != nil {
			return nil, err
		}
		r.CreatedAt = time.Unix(c, 0)
		r.ResolvedAt = time.Unix(res, 0)
		out = append(out, r)
	}
	return out, rows.Err()
}
