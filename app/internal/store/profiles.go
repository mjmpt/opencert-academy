package store

import (
	"context"
	"errors"
	"strings"
)

// Local profiles are the accounts of the offline desktop app (`oca local`).
// They have no email address and no password: the person at the computer
// picks a profile by name. Each one is a users row, so progress, attempts and
// preferences work exactly as for online accounts. The email column holds a
// unique placeholder under the reserved .invalid domain (RFC 2606), and the
// password hash is a value no password can match.
const ProfileDomain = "@profile.invalid"

// profileNoPassword is not a valid argon2id hash, so a password check against
// it always fails.
const profileNoPassword = "!local-profile"

// ProfileTerms is stored as the accepted terms version of a local profile: the
// offline app collects nothing, so there is nothing to accept.
const ProfileTerms = "local"

// ErrBadName means a profile name is empty or longer than MaxNameLen.
var ErrBadName = errors.New("profile name must be 1 to 80 bytes")

// IsProfile reports whether u is a local profile rather than an online account.
func IsProfile(u *User) bool { return u != nil && strings.HasSuffix(u.Email, ProfileDomain) }

// CreateProfile adds a local profile with the given display name.
func (s *Store) CreateProfile(ctx context.Context, name, lang string) (*User, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > MaxNameLen || strings.ContainsAny(name, "\r\n\t") {
		return nil, ErrBadName
	}
	token, _ := RandomToken()
	email := "profile-" + token[:20] + ProfileDomain
	now := s.now().Unix()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, lang, created_at, password_changed_at, email_verified_at, display_name, terms_version, terms_accepted_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		email, profileNoPassword, lang, now, now, now, name, ProfileTerms, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.UserByID(ctx, id)
}

// Profiles lists the local profiles by name.
func (s *Store) Profiles(ctx context.Context) ([]*User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+userCols+` FROM users WHERE email LIKE ? ORDER BY display_name COLLATE NOCASE, id`, "%"+ProfileDomain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
