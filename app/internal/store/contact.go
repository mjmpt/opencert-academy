package store

import (
	"context"
	"time"
)

// Messages sent through the Contact page. Each one is stored first, so nothing
// is lost when mail delivery fails or no team mailbox is configured yet.

// ContactTTL is how long a contact message is kept. The maintenance job
// deletes older ones.
const ContactTTL = 365 * 24 * time.Hour

// migrationContact is migration 8.
const migrationContact = `CREATE TABLE contact_messages (
		id INTEGER PRIMARY KEY,
		topic TEXT NOT NULL,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		subject TEXT NOT NULL,
		message TEXT NOT NULL,
		lang TEXT NOT NULL,
		user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
		created_at INTEGER NOT NULL,
		handled_at INTEGER
	);
	CREATE INDEX contact_messages_open ON contact_messages(handled_at, created_at);`

type ContactMessage struct {
	ID        int64
	Topic     string
	Name      string
	Email     string
	Subject   string
	Message   string
	Lang      string
	CreatedAt time.Time
}

// AddContact stores a message and returns its id. userID 0 means the sender
// was not signed in.
func (s *Store) AddContact(ctx context.Context, m ContactMessage, userID int64) (int64, error) {
	var uid any
	if userID > 0 {
		uid = userID
	}
	r, err := s.db.ExecContext(ctx, `INSERT INTO contact_messages (topic, name, email, subject, message, lang, user_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.Topic, m.Name, m.Email, m.Subject, m.Message, m.Lang, uid, s.now().Unix())
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// OpenContacts lists messages not yet marked handled, oldest first.
func (s *Store) OpenContacts(ctx context.Context) ([]ContactMessage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, topic, name, email, subject, message, lang, created_at FROM contact_messages WHERE handled_at IS NULL ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContactMessage
	for rows.Next() {
		var m ContactMessage
		var c int64
		if err := rows.Scan(&m.ID, &m.Topic, &m.Name, &m.Email, &m.Subject, &m.Message, &m.Lang, &c); err != nil {
			return nil, err
		}
		m.CreatedAt = time.Unix(c, 0)
		out = append(out, m)
	}
	return out, rows.Err()
}

// HandleContact marks a message handled.
func (s *Store) HandleContact(ctx context.Context, id int64) error {
	r, err := s.db.ExecContext(ctx, `UPDATE contact_messages SET handled_at = ? WHERE id = ? AND handled_at IS NULL`, s.now().Unix(), id)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// PurgeContacts deletes messages older than ContactTTL.
func (s *Store) PurgeContacts(ctx context.Context) (int64, error) {
	r, err := s.db.ExecContext(ctx, `DELETE FROM contact_messages WHERE created_at <= ?`, s.now().Add(-ContactTTL).Unix())
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
