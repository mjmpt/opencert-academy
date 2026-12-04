package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- RFC 6238 TOTP uses HMAC-SHA1; every authenticator app expects it
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// TOTP follows RFC 6238 with the settings every authenticator app supports:
// HMAC-SHA1, 6 digits, 30 second steps. A code is accepted for the current step
// and one step either side, to allow for clock drift.
const (
	TOTPDigits  = 6
	TOTPPeriod  = 30
	totpSkew    = 1
	secretBytes = 20 // 160 bits, as RFC 4226 recommends
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewTOTPSecret returns a random secret.
func NewTOTPSecret() ([]byte, error) {
	b := make([]byte, secretBytes)
	_, err := rand.Read(b)
	return b, err
}

// SecretText is the secret as people type it into an app: base32 in groups of four.
func SecretText(secret []byte) string {
	s := b32.EncodeToString(secret)
	var parts []string
	for len(s) > 4 {
		parts = append(parts, s[:4])
		s = s[4:]
	}
	return strings.Join(append(parts, s), " ")
}

// TOTPURI is the otpauth:// link that authenticator apps open or read from a QR code.
func TOTPURI(issuer, account string, secret []byte) string {
	v := url.Values{}
	v.Set("secret", b32.EncodeToString(secret))
	v.Set("issuer", issuer)
	v.Set("algorithm", "SHA1")
	v.Set("digits", fmt.Sprint(TOTPDigits))
	v.Set("period", fmt.Sprint(TOTPPeriod))
	label := url.PathEscape(issuer) + ":" + url.PathEscape(account)
	return "otpauth://totp/" + label + "?" + v.Encode()
}

// TOTPStep is the time step number for t.
func TOTPStep(t time.Time) int64 { return t.Unix() / TOTPPeriod }

// TOTPCode computes the code for one time step (RFC 4226 dynamic truncation).
func TOTPCode(secret []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step)) // #nosec G115 -- steps are positive Unix-time counters
	m := hmac.New(sha1.New, secret)
	m.Write(msg[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	n := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", n%1_000_000)
}

// CheckTOTP returns the matching step for code at time now, or ok=false. The
// caller must also make sure the step is newer than the last one used.
func CheckTOTP(secret []byte, code string, now time.Time) (step int64, ok bool) {
	code = NormalizeCode(code)
	if len(code) != TOTPDigits {
		return 0, false
	}
	cur := TOTPStep(now)
	for d := int64(-totpSkew); d <= totpSkew; d++ {
		if hmac.Equal([]byte(TOTPCode(secret, cur+d)), []byte(code)) {
			return cur + d, true
		}
	}
	return 0, false
}

// NormalizeCode drops spaces and dashes and upper-cases, so "abcd-efgh" and
// "123 456" are read the way people type them.
func NormalizeCode(s string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(strings.TrimSpace(s)))
}

// ---- recovery codes ----

const recoveryCodes = 10

// NewRecoveryCodes returns codes to show the user once, and the hashes to store.
// Each code has 50 bits of entropy (10 base32 characters), shown as XXXXX-XXXXX.
func NewRecoveryCodes() (codes, hashes []string, err error) {
	for i := 0; i < recoveryCodes; i++ {
		b := make([]byte, 7)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, err
		}
		c := b32.EncodeToString(b)[:10]
		codes = append(codes, c[:5]+"-"+c[5:])
		hashes = append(hashes, HashRecoveryCode(c))
	}
	return codes, hashes, nil
}

// HashRecoveryCode hashes a normalized code. Codes are random and single-use,
// so a plain SHA-256 is enough (no password stretching needed).
func HashRecoveryCode(code string) string {
	h := sha256.Sum256([]byte("oca-recovery:" + NormalizeCode(code)))
	return hex.EncodeToString(h[:])
}

// LooksLikeRecoveryCode tells a recovery code from a 6-digit app code.
func LooksLikeRecoveryCode(s string) bool { return len(NormalizeCode(s)) == 10 }

// ---- sealing secrets at rest ----

// Sealer encrypts small secrets (TOTP keys) with AES-256-GCM, so a copy of the
// database alone does not reveal them.
type Sealer struct{ aead cipher.AEAD }

// NewSealer derives the key from the server secret with a fixed label.
func NewSealer(serverSecret []byte) (*Sealer, error) {
	m := hmac.New(sha256.New, serverSecret)
	m.Write([]byte("oca:totp-seal:v1"))
	block, err := aes.NewCipher(m.Sum(nil))
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Sealer{aead}, nil
}

// Seal returns nonce||ciphertext. ad binds the value to its owner (the user ID).
func (s *Sealer) Seal(plain, ad []byte) ([]byte, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return s.aead.Seal(nonce, nonce, plain, ad), nil
}

var ErrSealed = errors.New("sealed value is invalid")

func (s *Sealer) Open(sealed, ad []byte) ([]byte, error) {
	n := s.aead.NonceSize()
	if len(sealed) < n {
		return nil, ErrSealed
	}
	out, err := s.aead.Open(nil, sealed[:n], sealed[n:], ad)
	if err != nil {
		return nil, ErrSealed
	}
	return out, nil
}
