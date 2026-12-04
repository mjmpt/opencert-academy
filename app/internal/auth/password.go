// Package auth holds password hashing, the breached-password check and rate limits.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- the HIBP range API is keyed by SHA-1; not used for any secret
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters from the OWASP password storage cheat sheet
// (m=19 MiB, t=2, p=1). About 20 MB of RAM per hash, which a 2 GB VM handles
// comfortably at sign-in rates.
const (
	argonTime    = 2
	argonMemory  = 19 * 1024
	argonThreads = 1
	argonKeyLen  = 32
	saltLen      = 16

	MinPasswordLen = 12
	MaxPasswordLen = 256 // bytes; well above the 64 character floor in the checklist
)

var (
	ErrPasswordShort = errors.New("password too short")
	ErrPasswordLong  = errors.New("password too long")
	ErrPasswordWeak  = errors.New("password misses a required character type")
)

// Password rule names, in the order the forms list them. The same names are
// used by the live checklist in app.js (data-rule attributes).
const (
	RuleLength = "length" // at least MinPasswordLen characters
	RuleLetter = "letter" // at least one letter (any script)
	RuleDigit  = "digit"  // at least one digit
	RuleSymbol = "symbol" // at least one punctuation mark, symbol or space
)

// PasswordRules lists the rules in display order.
var PasswordRules = []string{RuleLength, RuleLetter, RuleDigit, RuleSymbol}

// FailedRules returns the rules pw does not meet, in display order.
//
// The project asks for length plus letters, digits and special characters
// (2026-11-22). Upper and lower case are deliberately not required: Chinese,
// Hindi, Arabic, Bengali and Urdu have no letter case, and the site serves
// those languages. NIST SP 800-63B prefers length and a breach check over
// composition rules; both stay in place (HIBP in web.passwordProblem).
func FailedRules(pw string) []string {
	var letter, digit, symbol bool
	for _, r := range pw {
		switch {
		case unicode.IsLetter(r):
			letter = true
		case unicode.IsDigit(r):
			digit = true
		// Punctuation, symbols and spaces. Combining marks (Hindi and Bengali
		// vowel signs) are part of letters, not special characters.
		case unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.Is(unicode.Zs, r):
			symbol = true
		}
	}
	var out []string
	if utf8.RuneCountInString(pw) < MinPasswordLen {
		out = append(out, RuleLength)
	}
	if !letter {
		out = append(out, RuleLetter)
	}
	if !digit {
		out = append(out, RuleDigit)
	}
	if !symbol {
		out = append(out, RuleSymbol)
	}
	return out
}

// ValidatePassword checks length and the character-type rules.
func ValidatePassword(pw string) error {
	if len(pw) > MaxPasswordLen {
		return ErrPasswordLong
	}
	if utf8.RuneCountInString(pw) < MinPasswordLen {
		return ErrPasswordShort
	}
	if len(FailedRules(pw)) > 0 {
		return ErrPasswordWeak
	}
	return nil
}

// hashSlots caps how many argon2id runs happen at once. Each run allocates
// about 20 MB, so 50 sign-ins at the same moment would otherwise need 1 GB on
// a 2 GB VM. Extra requests wait their turn; the CPU is the limit anyway.
var hashSlots = make(chan struct{}, max(2, runtime.GOMAXPROCS(0)))

func argonKey(pw, salt []byte, t, m uint32, p uint8, keyLen uint32) []byte {
	hashSlots <- struct{}{}
	defer func() { <-hashSlots }()
	return argon2.IDKey(pw, salt, t, m, p, keyLen)
}

// HashPassword returns a PHC-format argon2id string.
func HashPassword(pw string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argonKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// CheckPassword compares pw with a stored hash in constant time.
func CheckPassword(pw, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	b64 := base64.RawStdEncoding
	salt, err1 := b64.DecodeString(parts[4])
	want, err2 := b64.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	// Bound the stored parameters so a corrupted row cannot make one sign-in
	// allocate gigabytes or spin for minutes.
	if m == 0 || m > 256*1024 || t == 0 || t > 10 || p == 0 || p > 8 || len(salt) < 8 || len(want) < 16 || len(want) > 64 {
		return false
	}
	got := argonKey([]byte(pw), salt, t, m, p, uint32(len(want))) // #nosec G115 -- len(want) is checked to be at most 64 above
	return subtle.ConstantTimeCompare(got, want) == 1
}

// DummyHash is checked against when an email is unknown, so a sign-in for a
// missing account takes as long as one for a real account.
var DummyHash = func() string { h, _ := HashPassword("not-a-real-password-placeholder"); return h }()

// BreachChecker reports whether a password appears in a known breach corpus.
type BreachChecker interface {
	Breached(ctx context.Context, pw string) (bool, error)
}

// HIBP uses the Have I Been Pwned range API (k-anonymity: only the first five
// hex characters of the SHA-1 leave the server).
type HIBP struct {
	Client *http.Client
	URL    string // defaults to https://api.pwnedpasswords.com/range/
}

func (h HIBP) Breached(ctx context.Context, pw string) (bool, error) {
	sum := sha1.Sum([]byte(pw)) // #nosec G401 -- required by the HIBP API; only a 5-character prefix is sent
	hexsum := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix, suffix := hexsum[:5], hexsum[5:]
	base := h.URL
	if base == "" {
		base = "https://api.pwnedpasswords.com/range/"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+prefix, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Add-Padding", "true")
	req.Header.Set("User-Agent", "OpenCertAcademy")
	c := h.Client
	if c == nil {
		c = &http.Client{Timeout: 4 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("hibp: status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return false, err
	}
	for _, line := range strings.Split(string(body), "\n") {
		hashPart, count, ok := strings.Cut(strings.TrimSpace(line), ":")
		if ok && strings.EqualFold(hashPart, suffix) && count != "0" {
			return true, nil
		}
	}
	return false, nil
}

// NoBreachCheck is used offline and in tests.
type NoBreachCheck struct{}

func (NoBreachCheck) Breached(context.Context, string) (bool, error) { return false, nil }

// Limiter is a fixed-window counter per key, kept in memory. One VM, one
// process, so memory is enough; the map is swept every minute.
type Limiter struct {
	mu   sync.Mutex
	hits map[string]*window
	now  func() time.Time
}

type window struct {
	start time.Time
	n     int
	span  time.Duration
}

func NewLimiter() *Limiter {
	l := &Limiter{hits: map[string]*window{}, now: time.Now}
	go func() {
		for range time.Tick(time.Minute) {
			l.sweep()
		}
	}()
	return l
}

// Allow records one hit for key and reports whether it is within limit per span.
func (l *Limiter) Allow(key string, limit int, span time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	w, ok := l.hits[key]
	if !ok || now.Sub(w.start) >= w.span {
		w = &window{start: now, span: span}
		l.hits[key] = w
	}
	w.n++
	return w.n <= limit
}

func (l *Limiter) sweep() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for k, w := range l.hits {
		if now.Sub(w.start) >= w.span {
			delete(l.hits, k)
		}
	}
}

// SetClock replaces the clock (tests only).
func (l *Limiter) SetClock(f func() time.Time) {
	l.mu.Lock()
	l.now = f
	l.mu.Unlock()
}
