package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Consent events are the auditable record of every acceptance of the Terms of
// Use and the Privacy Notice (migration 5).
//
// The table is append-only: SQLite triggers refuse DELETE, and refuse UPDATE
// except the one change account deletion needs (user_id set to NULL). Each row
// is chained to the one before it:
//
//	row_hash = hex(SHA-256("oca-consent-v1\n" + prev_hash + "\n" + canonical))
//
// where canonical is the JSON array of the row's fields in this order: id,
// event, document, doc_version, doc_sha256, lang, accepted_at, ip_hash, ua,
// method, email_hmac. The first row's prev_hash is GenesisHash. user_id is left
// out on purpose, because it is cleared when the account is deleted; the keyed
// email hash (email_hmac) is what ties a row to a person, and it is covered.
// Editing, removing or reordering any row breaks the chain from that row on,
// which VerifyConsentChain reports.

// Consent event kinds and documents.
const (
	ConsentAccept   = "accept"
	ConsentReaccept = "reaccept"
	ConsentWithdraw = "withdraw-on-delete"

	DocTerms   = "terms"
	DocPrivacy = "privacy"
)

// GenesisHash is the prev_hash of the first row in the chain.
var GenesisHash = strings.Repeat("0", 64)

// MaxConsentUA bounds the user-agent text kept with a consent event (bytes).
const MaxConsentUA = 200

type ConsentEvent struct {
	ID         int64
	UserID     int64 // 0 once the account was deleted
	Event      string
	Document   string
	DocVersion string
	DocSHA256  string // SHA-256 of the exact Markdown served for Lang
	Lang       string
	AcceptedAt string // UTC, RFC 3339; for a withdraw event, when it happened
	IPHash     string // HMAC-SHA256 of the client IP with the server secret
	UA         string
	Method     string // "signup-form", "reaccept-form", "account-delete"
	EmailHMAC  string // HMAC-SHA256 of the lowercase email with the server secret
	PrevHash   string
	RowHash    string
}

// Time parses AcceptedAt (zero time if it does not parse).
func (e ConsentEvent) Time() time.Time {
	t, _ := time.Parse(time.RFC3339, e.AcceptedAt)
	return t
}

// TruncateUA shortens a user-agent string to MaxConsentUA bytes without
// splitting a UTF-8 character.
func TruncateUA(ua string) string {
	if len(ua) <= MaxConsentUA {
		return ua
	}
	ua = ua[:MaxConsentUA]
	for len(ua) > 0 && !utf8.ValidString(ua) {
		ua = ua[:len(ua)-1]
	}
	return ua
}

// consentRowHash computes row_hash for e (ID and PrevHash must be set).
func consentRowHash(e ConsentEvent) string {
	canon, _ := json.Marshal([]any{e.ID, e.Event, e.Document, e.DocVersion, e.DocSHA256, e.Lang, e.AcceptedAt, e.IPHash, e.UA, e.Method, e.EmailHMAC})
	h := sha256.New()
	h.Write([]byte("oca-consent-v1\n" + e.PrevHash + "\n"))
	h.Write(canon)
	return hex.EncodeToString(h.Sum(nil))
}

// appendConsent adds one event at the end of the chain. The caller holds
// consentMu and owns tx. AcceptedAt defaults to now.
func (s *Store) appendConsent(ctx context.Context, tx *sql.Tx, e ConsentEvent) error {
	switch e.Event {
	case ConsentAccept, ConsentReaccept, ConsentWithdraw:
	default:
		return fmt.Errorf("unknown consent event %q", e.Event)
	}
	if e.Document != DocTerms && e.Document != DocPrivacy {
		return fmt.Errorf("unknown consent document %q", e.Document)
	}
	if e.DocVersion == "" || e.DocSHA256 == "" || e.EmailHMAC == "" {
		return errors.New("consent event needs doc_version, doc_sha256 and email_hmac")
	}
	if e.AcceptedAt == "" {
		e.AcceptedAt = s.now().UTC().Format(time.RFC3339)
	}
	e.UA = TruncateUA(e.UA)
	var lastID sql.NullInt64
	var lastHash sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT id, row_hash FROM consent_events ORDER BY id DESC LIMIT 1`).Scan(&lastID, &lastHash)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		e.ID, e.PrevHash = 1, GenesisHash
	case err != nil:
		return err
	default:
		e.ID, e.PrevHash = lastID.Int64+1, lastHash.String
	}
	e.RowHash = consentRowHash(e)
	var uid any
	if e.UserID > 0 {
		uid = e.UserID
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO consent_events
		(id, user_id, event, document, doc_version, doc_sha256, lang, accepted_at, ip_hash, ua, method, email_hmac, prev_hash, row_hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, uid, e.Event, e.Document, e.DocVersion, e.DocSHA256, e.Lang, e.AcceptedAt, e.IPHash, e.UA, e.Method, e.EmailHMAC, e.PrevHash, e.RowHash)
	return err
}

const consentCols = `id, user_id, event, document, doc_version, doc_sha256, lang, accepted_at, ip_hash, ua, method, email_hmac, prev_hash, row_hash`

func scanConsent(row interface{ Scan(...any) error }) (ConsentEvent, error) {
	var e ConsentEvent
	var uid sql.NullInt64
	err := row.Scan(&e.ID, &uid, &e.Event, &e.Document, &e.DocVersion, &e.DocSHA256, &e.Lang, &e.AcceptedAt, &e.IPHash, &e.UA, &e.Method, &e.EmailHMAC, &e.PrevHash, &e.RowHash)
	e.UserID = uid.Int64
	return e, err
}

// ConsentEvents lists a user's consent events, oldest first.
func (s *Store) ConsentEvents(ctx context.Context, userID int64) ([]ConsentEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+consentCols+` FROM consent_events WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ConsentEvent
	for rows.Next() {
		e, err := scanConsent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ConsentByEmailHMAC finds the events of a person by the keyed hash of their
// email address, also after the account was deleted (for a legal claim).
func (s *Store) ConsentByEmailHMAC(ctx context.Context, emailHMAC string) ([]ConsentEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+consentCols+` FROM consent_events WHERE email_hmac = ? ORDER BY id`, emailHMAC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ConsentEvent
	for rows.Next() {
		e, err := scanConsent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// DeleteUserWithConsent deletes an account and first appends one
// "withdraw-on-delete" event per document the user accepted, copying the
// document version, hash, language and email HMAC of the latest acceptance.
// method says who deleted it ("account-delete" for the user, "retention-job"
// for automatic deletion); ipHash and ua may be empty for jobs. Accounts with
// no consent rows (created before migration 5) are simply deleted.
func (s *Store) DeleteUserWithConsent(ctx context.Context, userID int64, method, ipHash, ua string) error {
	evs, err := s.ConsentEvents(ctx, userID)
	if err != nil {
		return err
	}
	latest := map[string]ConsentEvent{}
	var order []string
	for _, e := range evs {
		if e.Event == ConsentWithdraw {
			continue
		}
		if _, seen := latest[e.Document]; !seen {
			order = append(order, e.Document)
		}
		latest[e.Document] = e
	}
	var withdraw []ConsentEvent
	for _, d := range order {
		e := latest[d]
		withdraw = append(withdraw, ConsentEvent{Event: ConsentWithdraw, Document: d, DocVersion: e.DocVersion, DocSHA256: e.DocSHA256,
			Lang: e.Lang, IPHash: ipHash, UA: ua, Method: method, EmailHMAC: e.EmailHMAC})
	}
	return s.DeleteUser(ctx, userID, withdraw...)
}

// ChainBreak is one problem found while walking the consent chain.
type ChainBreak struct {
	ID     int64
	Reason string
}

func (b ChainBreak) String() string { return fmt.Sprintf("row %d: %s", b.ID, b.Reason) }

// ChainReport is the result of VerifyConsentChain.
type ChainReport struct {
	Rows   int
	Head   string // row_hash of the last row (GenesisHash when empty)
	Breaks []ChainBreak
}

// VerifyConsentChain walks every consent event in id order, recomputes each
// row_hash and checks that each prev_hash equals the row_hash before it. It
// also checks that ids have no gaps and that both protecting triggers exist.
// A row removed from the end of the chain cannot be seen this way: keep a copy
// of Head outside the database (for example in the backup log) and compare.
func (s *Store) VerifyConsentChain(ctx context.Context) (*ChainReport, error) {
	rep := &ChainReport{Head: GenesisHash}
	for _, trg := range []string{"consent_events_no_delete", "consent_events_no_update"} {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trg).Scan(&n); err != nil {
			return nil, err
		}
		if n == 0 {
			rep.Breaks = append(rep.Breaks, ChainBreak{0, "trigger " + trg + " is missing"})
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+consentCols+` FROM consent_events ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	prev := GenesisHash
	var lastID int64
	for rows.Next() {
		e, err := scanConsent(rows)
		if err != nil {
			return nil, err
		}
		rep.Rows++
		if e.ID != lastID+1 {
			rep.Breaks = append(rep.Breaks, ChainBreak{e.ID, fmt.Sprintf("id gap: previous row is %d", lastID)})
		}
		if e.PrevHash != prev {
			rep.Breaks = append(rep.Breaks, ChainBreak{e.ID, "prev_hash does not match the row before (row removed, inserted or reordered)"})
		}
		if got := consentRowHash(e); got != e.RowHash {
			rep.Breaks = append(rep.Breaks, ChainBreak{e.ID, "row_hash does not match the row's content (row edited)"})
		}
		if _, err := time.Parse(time.RFC3339, e.AcceptedAt); err != nil {
			rep.Breaks = append(rep.Breaks, ChainBreak{e.ID, "accepted_at is not RFC 3339"})
		}
		prev, lastID = e.RowHash, e.ID
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rep.Head = prev
	return rep, nil
}
