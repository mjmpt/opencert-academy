// Package store keeps users, sessions, one-time tokens and simulation attempts
// in SQLite (WAL mode). Every query uses placeholders, never string building.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db  *sql.DB
	now func() time.Time
	// consentMu serialises appends to the consent hash chain within this
	// process; UNIQUE(prev_hash) stops a fork if two processes race.
	consentMu sync.Mutex
}

// Open opens (or creates) the database at path and applies migrations.
func Open(path string) (*Store, error) {
	dsn := "file:" + filepath.ToSlash(path) + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	s := &Store{db: db, now: time.Now}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	// The database holds password hashes and sealed TOTP secrets. The data
	// directory is mode 0700 and the service runs with UMask 0077, but pin
	// the files to 0600 anyway so a loose umask cannot expose them.
	if path != ":memory:" {
		for _, suffix := range []string{"", "-wal", "-shm"} {
			_ = os.Chmod(path+suffix, 0o600)
		}
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// SetClock replaces the clock (tests only).
func (s *Store) SetClock(f func() time.Time) { s.now = f }

var migrations = []string{
	`CREATE TABLE users (
		id INTEGER PRIMARY KEY,
		email TEXT NOT NULL UNIQUE COLLATE NOCASE,
		password_hash TEXT NOT NULL,
		lang TEXT NOT NULL DEFAULT 'en',
		email_verified_at INTEGER,
		created_at INTEGER NOT NULL,
		password_changed_at INTEGER NOT NULL,
		failed_logins INTEGER NOT NULL DEFAULT 0,
		locked_until INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE sessions (
		id_hash TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at INTEGER NOT NULL,
		last_seen_at INTEGER NOT NULL,
		expires_at INTEGER NOT NULL,
		user_agent TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX sessions_user ON sessions(user_id);
	CREATE TABLE tokens (
		hash TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		purpose TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		expires_at INTEGER NOT NULL,
		used_at INTEGER
	);
	CREATE TABLE attempts (
		id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		exam TEXT NOT NULL,
		lang TEXT NOT NULL,
		question_ids TEXT NOT NULL,
		started_at INTEGER NOT NULL,
		deadline_at INTEGER NOT NULL,
		finished_at INTEGER,
		answers TEXT NOT NULL DEFAULT '{}',
		correct INTEGER NOT NULL DEFAULT 0,
		domain_scores TEXT NOT NULL DEFAULT '[]'
	);
	CREATE INDEX attempts_user ON attempts(user_id, started_at);
	CREATE TABLE reports (
		id INTEGER PRIMARY KEY,
		item_id TEXT NOT NULL,
		lang TEXT NOT NULL,
		user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
		message TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		resolved_at INTEGER
	);`,
	// 2: two-step sign-in (TOTP) and report resolution.
	`ALTER TABLE users ADD COLUMN totp_secret BLOB;
	ALTER TABLE users ADD COLUMN totp_enabled_at INTEGER;
	ALTER TABLE users ADD COLUMN totp_last_step INTEGER NOT NULL DEFAULT 0;
	CREATE TABLE recovery_codes (
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		code_hash TEXT NOT NULL,
		used_at INTEGER,
		PRIMARY KEY (user_id, code_hash)
	);
	ALTER TABLE reports ADD COLUMN resolved_by INTEGER REFERENCES users(id) ON DELETE SET NULL;
	ALTER TABLE reports ADD COLUMN resolution TEXT NOT NULL DEFAULT '';`,
	// 3: lessons a learner marked as done.
	`CREATE TABLE lesson_progress (
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		exam TEXT NOT NULL,
		lesson_id TEXT NOT NULL,
		done_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, exam, lesson_id)
	);`,
	// 4: preferences (color theme, optional display name) and proof of which
	// terms version the user accepted at sign-up.
	`ALTER TABLE users ADD COLUMN theme TEXT NOT NULL DEFAULT 'system';
	ALTER TABLE users ADD COLUMN display_name TEXT NOT NULL DEFAULT '';
	ALTER TABLE users ADD COLUMN terms_version TEXT NOT NULL DEFAULT '';
	ALTER TABLE users ADD COLUMN terms_accepted_at INTEGER;`,
	// 5: append-only, hash-chained record of every acceptance of the terms and
	// the privacy notice (see consent.go). The only change a row may ever get is
	// losing its user_id when the account is deleted.
	`CREATE TABLE consent_events (
		id INTEGER PRIMARY KEY,
		user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
		event TEXT NOT NULL CHECK (event IN ('accept', 'reaccept', 'withdraw-on-delete')),
		document TEXT NOT NULL CHECK (document IN ('terms', 'privacy')),
		doc_version TEXT NOT NULL,
		doc_sha256 TEXT NOT NULL,
		lang TEXT NOT NULL,
		accepted_at TEXT NOT NULL,
		ip_hash TEXT NOT NULL,
		ua TEXT NOT NULL,
		method TEXT NOT NULL,
		email_hmac TEXT NOT NULL,
		prev_hash TEXT NOT NULL UNIQUE,
		row_hash TEXT NOT NULL UNIQUE
	);
	CREATE INDEX consent_events_user ON consent_events(user_id);
	CREATE TRIGGER consent_events_no_delete BEFORE DELETE ON consent_events
	BEGIN
		SELECT RAISE(ABORT, 'consent_events is append-only');
	END;
	CREATE TRIGGER consent_events_no_update BEFORE UPDATE ON consent_events
	WHEN NOT (OLD.user_id IS NOT NULL AND NEW.user_id IS NULL
		AND NEW.id IS OLD.id AND NEW.event IS OLD.event AND NEW.document IS OLD.document
		AND NEW.doc_version IS OLD.doc_version AND NEW.doc_sha256 IS OLD.doc_sha256
		AND NEW.lang IS OLD.lang AND NEW.accepted_at IS OLD.accepted_at
		AND NEW.ip_hash IS OLD.ip_hash AND NEW.ua IS OLD.ua AND NEW.method IS OLD.method
		AND NEW.email_hmac IS OLD.email_hmac AND NEW.prev_hash IS OLD.prev_hash
		AND NEW.row_hash IS OLD.row_hash)
	BEGIN
		SELECT RAISE(ABORT, 'consent_events is append-only');
	END;`,
	// 6: last use of each account and pending inactivity warnings (retention.go).
	migrationRetention,
	// 7: simulation mode (learn or exam) and one-time password reset codes
	// sent by email (codes.go). Only a keyed hash of each code is stored.
	`ALTER TABLE attempts ADD COLUMN mode TEXT NOT NULL DEFAULT 'exam';
	CREATE TABLE reset_codes (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		code_hash TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		expires_at INTEGER NOT NULL,
		tries INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX attempts_exam_started ON attempts(exam, started_at);
	CREATE INDEX lesson_progress_exam_done ON lesson_progress(exam, done_at);`,
	// 8: messages from the Contact page (contact.go).
	migrationContact,
}

func (s *Store) migrate(ctx context.Context) error {
	var v int
	if err := s.db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&v); err != nil {
		return err
	}
	for i := v; i < len(migrations); i++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		// PRAGMA does not take placeholders; i is an int we control.
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// RandomToken returns a URL-safe random token and the hash stored for it.
func RandomToken() (token, hash string) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	token = hex.EncodeToString(b)
	return token, HashToken(token)
}

// HashToken is how tokens are stored: the database never holds a usable token.
func HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// ---- users ----

type User struct {
	ID                int64
	Email             string
	PasswordHash      string
	Lang              string
	EmailVerified     bool
	CreatedAt         time.Time
	PasswordChangedAt time.Time
	FailedLogins      int
	LockedUntil       time.Time
	TOTPEnabled       bool
	Theme             string // "system", "light" or "dark"
	Name              string // optional display name, may be empty
	TermsVersion      string // version of the terms accepted at sign-up
	TermsAcceptedAt   *time.Time
}

const userCols = `id, email, password_hash, lang, email_verified_at, created_at, password_changed_at, failed_logins, locked_until, totp_enabled_at, theme, display_name, terms_version, terms_accepted_at`

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	var verified, totp, terms sql.NullInt64
	var created, changed, locked int64
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Lang, &verified, &created, &changed, &u.FailedLogins, &locked, &totp, &u.Theme, &u.Name, &u.TermsVersion, &terms)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if terms.Valid {
		t := time.Unix(terms.Int64, 0)
		u.TermsAcceptedAt = &t
	}
	u.EmailVerified = verified.Valid
	u.TOTPEnabled = totp.Valid
	u.CreatedAt = time.Unix(created, 0)
	u.PasswordChangedAt = time.Unix(changed, 0)
	u.LockedUntil = time.Unix(locked, 0)
	return &u, nil
}

var ErrEmailTaken = errors.New("email already registered")

func (s *Store) CreateUser(ctx context.Context, email, passwordHash, lang string) (*User, error) {
	now := s.now().Unix()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, lang, created_at, password_changed_at) VALUES (?, ?, ?, ?, ?)`,
		email, passwordHash, lang, now, now)
	if err != nil {
		if isUnique(err) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.UserByID(ctx, id)
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func (s *Store) UserByID(ctx context.Context, id int64) (*User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE id = ?`, id))
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE email = ?`, email))
}

func (s *Store) MarkVerified(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET email_verified_at = COALESCE(email_verified_at, ?) WHERE id = ?`, s.now().Unix(), userID)
	return err
}

func (s *Store) SetLang(ctx context.Context, userID int64, lang string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET lang = ? WHERE id = ?`, lang, userID)
	return err
}

// Themes a user can pick. "system" follows the operating system setting.
var Themes = []string{"system", "light", "dark"}

// ValidTheme reports whether t is one of Themes.
func ValidTheme(t string) bool {
	for _, x := range Themes {
		if x == t {
			return true
		}
	}
	return false
}

func (s *Store) SetTheme(ctx context.Context, userID int64, theme string) error {
	if !ValidTheme(theme) {
		return fmt.Errorf("unknown theme %q", theme)
	}
	_, err := s.db.ExecContext(ctx, `UPDATE users SET theme = ? WHERE id = ?`, theme, userID)
	return err
}

// MaxNameLen bounds the optional display name (in bytes).
const MaxNameLen = 80

func (s *Store) SetName(ctx context.Context, userID int64, name string) error {
	name = strings.TrimSpace(name)
	if len(name) > MaxNameLen {
		return fmt.Errorf("name too long")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE users SET display_name = ? WHERE id = ?`, name, userID)
	return err
}

// AcceptTerms records which terms version the user accepted, and when, and
// appends the matching consent events (one per document) in the same
// transaction, so the account and its proof of consent never disagree.
func (s *Store) AcceptTerms(ctx context.Context, userID int64, version string, events []ConsentEvent) error {
	s.consentMu.Lock()
	defer s.consentMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET terms_version = ?, terms_accepted_at = ? WHERE id = ?`, version, s.now().Unix(), userID); err != nil {
		return err
	}
	for _, e := range events {
		e.UserID = userID
		if err := s.appendConsent(ctx, tx, e); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SetPassword stores a new hash and ends every session of the user.
func (s *Store) SetPassword(ctx context.Context, userID int64, hash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, password_changed_at = ?, failed_logins = 0, locked_until = 0 WHERE id = ?`, hash, s.now().Unix(), userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// RecordFailedLogin counts a failed sign-in. From the fifth failure on, the
// account is locked for 1, 2, 4 ... minutes, capped at one hour.
func (s *Store) RecordFailedLogin(ctx context.Context, userID int64) error {
	u, err := s.UserByID(ctx, userID)
	if err != nil {
		return err
	}
	n := u.FailedLogins + 1
	var locked int64
	if n >= 5 {
		mins := 1 << min(n-5, 6)
		if mins > 60 {
			mins = 60
		}
		locked = s.now().Add(time.Duration(mins) * time.Minute).Unix()
	}
	_, err = s.db.ExecContext(ctx, `UPDATE users SET failed_logins = ?, locked_until = ? WHERE id = ?`, n, locked, userID)
	return err
}

func (s *Store) ResetFailedLogins(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET failed_logins = 0, locked_until = 0 WHERE id = ?`, userID)
	return err
}

// DeleteUser removes the user. Sessions, tokens and attempts go with it
// (ON DELETE CASCADE); reports stay but lose the link to the user. Consent
// events stay too (legal obligation, defence of claims): the withdraw events
// given here are appended first, then every consent row of the user loses its
// user_id. The rows keep only the keyed hash of the email address.
func (s *Store) DeleteUser(ctx context.Context, userID int64, withdraw ...ConsentEvent) error {
	s.consentMu.Lock()
	defer s.consentMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, e := range withdraw {
		e.UserID = userID
		if err := s.appendConsent(ctx, tx, e); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE consent_events SET user_id = NULL WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- sessions ----

const SessionTTL = 30 * 24 * time.Hour

type Session struct {
	IDHash     string
	UserID     int64
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
	UserAgent  string
}

// CreateSession returns the cookie token. Only its hash is stored.
func (s *Store) CreateSession(ctx context.Context, userID int64, userAgent string) (string, error) {
	token, hash := RandomToken()
	if len(userAgent) > 200 {
		userAgent = userAgent[:200]
	}
	now := s.now()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (id_hash, user_id, created_at, last_seen_at, expires_at, user_agent) VALUES (?, ?, ?, ?, ?, ?)`,
		hash, userID, now.Unix(), now.Unix(), now.Add(SessionTTL).Unix(), userAgent)
	if err == nil {
		err = s.MarkActive(ctx, userID) // a sign-in cancels a pending inactivity warning
	}
	return token, err
}

// SessionUser resolves a cookie token to its user. Expired sessions are removed.
func (s *Store) SessionUser(ctx context.Context, token string) (*User, *Session, error) {
	hash := HashToken(token)
	var sess Session
	var created, seen, expires int64
	err := s.db.QueryRowContext(ctx, `SELECT id_hash, user_id, created_at, last_seen_at, expires_at, user_agent FROM sessions WHERE id_hash = ?`, hash).
		Scan(&sess.IDHash, &sess.UserID, &created, &seen, &expires, &sess.UserAgent)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	now := s.now()
	if now.Unix() >= expires {
		s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = ?`, hash)
		return nil, nil, ErrNotFound
	}
	sess.CreatedAt, sess.LastSeenAt, sess.ExpiresAt = time.Unix(created, 0), time.Unix(seen, 0), time.Unix(expires, 0)
	if now.Sub(sess.LastSeenAt) > 10*time.Minute {
		s.db.ExecContext(ctx, `UPDATE sessions SET last_seen_at = ? WHERE id_hash = ?`, now.Unix(), hash)
		s.MarkActive(ctx, sess.UserID) // retention: the account is in use
	}
	u, err := s.UserByID(ctx, sess.UserID)
	if err != nil {
		return nil, nil, err
	}
	return u, &sess, nil
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = ?`, HashToken(token))
	return err
}

// DeleteSessionByHash ends one session, only if it belongs to userID.
func (s *Store) DeleteSessionByHash(ctx context.Context, userID int64, hash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = ? AND user_id = ?`, hash, userID)
	return err
}

func (s *Store) ListSessions(ctx context.Context, userID int64) ([]Session, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id_hash, user_id, created_at, last_seen_at, expires_at, user_agent FROM sessions WHERE user_id = ? AND expires_at > ? ORDER BY last_seen_at DESC`, userID, s.now().Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var x Session
		var c, l, e int64
		if err := rows.Scan(&x.IDHash, &x.UserID, &c, &l, &e, &x.UserAgent); err != nil {
			return nil, err
		}
		x.CreatedAt, x.LastSeenAt, x.ExpiresAt = time.Unix(c, 0), time.Unix(l, 0), time.Unix(e, 0)
		out = append(out, x)
	}
	return out, rows.Err()
}

// ---- one-time tokens (email verification, password reset) ----

const (
	PurposeVerify = "verify"
	PurposeReset  = "reset"
	PurposeMFA    = "mfa" // password checked, waiting for the second step
)

// PeekToken returns the user of a valid, unused token without consuming it.
func (s *Store) PeekToken(ctx context.Context, token, purpose string) (int64, error) {
	var userID int64
	err := s.db.QueryRowContext(ctx,
		`SELECT user_id FROM tokens WHERE hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?`,
		HashToken(token), purpose, s.now().Unix()).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return userID, err
}

// CreateToken issues a single-use token. Older unused tokens of the same
// purpose for the same user are dropped, so only the newest link works.
func (s *Store) CreateToken(ctx context.Context, userID int64, purpose string, ttl time.Duration) (string, error) {
	token, hash := RandomToken()
	now := s.now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM tokens WHERE user_id = ? AND purpose = ? AND used_at IS NULL`, userID, purpose); err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO tokens (hash, user_id, purpose, created_at, expires_at) VALUES (?, ?, ?, ?, ?)`,
		hash, userID, purpose, now.Unix(), now.Add(ttl).Unix()); err != nil {
		return "", err
	}
	return token, tx.Commit()
}

// ConsumeToken marks a token used and returns its user ID. It fails when the
// token is unknown, already used, expired or issued for another purpose.
func (s *Store) ConsumeToken(ctx context.Context, token, purpose string) (int64, error) {
	now := s.now().Unix()
	var userID int64
	err := s.db.QueryRowContext(ctx,
		`UPDATE tokens SET used_at = ? WHERE hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ? RETURNING user_id`,
		now, HashToken(token), purpose, now).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return userID, err
}

// ---- simulation attempts ----

type Attempt struct {
	ID           string
	UserID       int64
	Exam         string
	Lang         string
	QuestionIDs  []string
	StartedAt    time.Time
	DeadlineAt   time.Time
	FinishedAt   *time.Time
	Answers      map[string][]string
	Correct      int
	DomainScores json.RawMessage
	Mode         string // ModeExam (timed, answers at the end) or ModeLearn (answers while you go)
}

// Simulation modes.
const (
	ModeExam  = "exam"
	ModeLearn = "learn"
)

func (a *Attempt) Finished() bool { return a.FinishedAt != nil }

// Learning reports whether the attempt is in learning mode.
func (a *Attempt) Learning() bool { return a.Mode == ModeLearn }

func (s *Store) CreateAttempt(ctx context.Context, userID int64, exam, lang string, ids []string, minutes int, mode string) (*Attempt, error) {
	if mode != ModeLearn {
		mode = ModeExam
	}
	id, _ := RandomToken()
	id = id[:24]
	now := s.now()
	idsJSON, _ := json.Marshal(ids)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO attempts (id, user_id, exam, lang, question_ids, started_at, deadline_at, mode) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, userID, exam, lang, string(idsJSON), now.Unix(), now.Add(time.Duration(minutes)*time.Minute).Unix(), mode)
	if err != nil {
		return nil, err
	}
	return s.Attempt(ctx, userID, id)
}

const attemptCols = `id, user_id, exam, lang, question_ids, started_at, deadline_at, finished_at, answers, correct, domain_scores, mode`

func scanAttempt(row interface{ Scan(...any) error }) (*Attempt, error) {
	var a Attempt
	var ids, answers, domains string
	var started, deadline int64
	var finished sql.NullInt64
	err := row.Scan(&a.ID, &a.UserID, &a.Exam, &a.Lang, &ids, &started, &deadline, &finished, &answers, &a.Correct, &domains, &a.Mode)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.StartedAt, a.DeadlineAt = time.Unix(started, 0), time.Unix(deadline, 0)
	if finished.Valid {
		t := time.Unix(finished.Int64, 0)
		a.FinishedAt = &t
	}
	if err := json.Unmarshal([]byte(ids), &a.QuestionIDs); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(answers), &a.Answers); err != nil {
		return nil, err
	}
	a.DomainScores = json.RawMessage(domains)
	return &a, nil
}

// Attempt loads an attempt only if it belongs to userID. Another user's attempt
// looks the same as a missing one.
func (s *Store) Attempt(ctx context.Context, userID int64, id string) (*Attempt, error) {
	return scanAttempt(s.db.QueryRowContext(ctx, `SELECT `+attemptCols+` FROM attempts WHERE id = ? AND user_id = ?`, id, userID))
}

func (s *Store) ListAttempts(ctx context.Context, userID int64, limit int) ([]*Attempt, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+attemptCols+` FROM attempts WHERE user_id = ? ORDER BY started_at DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Attempt
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// RecentQuestions counts how often each question appeared in the user's last
// limit attempts at exam. Simulations use it to rotate through the pool.
func (s *Store) RecentQuestions(ctx context.Context, userID int64, exam string, limit int) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT question_ids FROM attempts WHERE user_id = ? AND exam = ? ORDER BY started_at DESC LIMIT ?`, userID, exam, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ids []string
		if json.Unmarshal([]byte(raw), &ids) != nil {
			continue
		}
		for _, id := range ids {
			out[id]++
		}
	}
	return out, rows.Err()
}

// CountAttemptsSince is used to rate-limit simulation starts per user.
func (s *Store) CountAttemptsSince(ctx context.Context, userID int64, since time.Time) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM attempts WHERE user_id = ? AND started_at >= ?`, userID, since.Unix()).Scan(&n)
	return n, err
}

// FinishAttempt stores the answers and score once. A second call does nothing.
func (s *Store) FinishAttempt(ctx context.Context, userID int64, id string, answers map[string][]string, correct int, domainScores any) error {
	a, _ := json.Marshal(answers)
	d, _ := json.Marshal(domainScores)
	_, err := s.db.ExecContext(ctx,
		`UPDATE attempts SET finished_at = ?, answers = ?, correct = ?, domain_scores = ? WHERE id = ? AND user_id = ? AND finished_at IS NULL`,
		s.now().Unix(), string(a), correct, string(d), id, userID)
	return err
}

// ---- problem reports ----

func (s *Store) AddReport(ctx context.Context, itemID, lang string, userID int64, message string) error {
	var uid any
	if userID > 0 {
		uid = userID
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO reports (item_id, lang, user_id, message, created_at) VALUES (?, ?, ?, ?, ?)`,
		itemID, lang, uid, message, s.now().Unix())
	return err
}

type Report struct {
	ID        int64
	ItemID    string
	Lang      string
	Message   string
	CreatedAt time.Time
}

func (s *Store) OpenReports(ctx context.Context) ([]Report, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, item_id, lang, message, created_at FROM reports WHERE resolved_at IS NULL ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Report
	for rows.Next() {
		var r Report
		var c int64
		if err := rows.Scan(&r.ID, &r.ItemID, &r.Lang, &r.Message, &c); err != nil {
			return nil, err
		}
		r.CreatedAt = time.Unix(c, 0)
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---- data export ----

// Export returns everything stored about a user, for the GDPR/LGPD export.
func (s *Store) Export(ctx context.Context, userID int64) (map[string]any, error) {
	u, err := s.UserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	sessions, err := s.ListSessions(ctx, userID)
	if err != nil {
		return nil, err
	}
	attempts, err := s.ListAttempts(ctx, userID, 10000)
	if err != nil {
		return nil, err
	}
	var sess []map[string]any
	for _, x := range sessions {
		sess = append(sess, map[string]any{"created_at": x.CreatedAt.UTC(), "last_seen_at": x.LastSeenAt.UTC(), "user_agent": x.UserAgent})
	}
	progress, err := s.AllProgress(ctx, userID)
	if err != nil {
		return nil, err
	}
	consents, err := s.ConsentEvents(ctx, userID)
	if err != nil {
		return nil, err
	}
	cons := []map[string]any{}
	for _, c := range consents {
		cons = append(cons, map[string]any{
			"id": c.ID, "event": c.Event, "document": c.Document, "doc_version": c.DocVersion,
			"doc_sha256": c.DocSHA256, "lang": c.Lang, "accepted_at": c.AcceptedAt, "method": c.Method,
			"ua": c.UA, "ip_hash": c.IPHash, "email_hmac": c.EmailHMAC, "prev_hash": c.PrevHash, "row_hash": c.RowHash,
		})
	}
	var atts []map[string]any
	for _, a := range attempts {
		atts = append(atts, map[string]any{
			"exam": a.Exam, "lang": a.Lang, "questions": a.QuestionIDs, "answers": a.Answers,
			"correct": a.Correct, "domains": a.DomainScores, "started_at": a.StartedAt.UTC(), "finished_at": a.FinishedAt,
		})
	}
	return map[string]any{
		"account": map[string]any{
			"email": u.Email, "name": u.Name, "lang": u.Lang, "theme": u.Theme, "email_verified": u.EmailVerified,
			"created_at": u.CreatedAt.UTC(), "password_changed_at": u.PasswordChangedAt.UTC(),
			"two_step_sign_in":  u.TOTPEnabled, // the secret itself is never exported
			"terms_version":     u.TermsVersion,
			"terms_accepted_at": u.TermsAcceptedAt,
		},
		"sessions":       sess,
		"simulations":    atts,
		"lessons_done":   progress,
		"consent_events": cons,
		"exported_at":    s.now().UTC(),
	}, nil
}
