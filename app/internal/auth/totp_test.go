package auth

import (
	"strings"
	"testing"
	"time"
)

// RFC 6238 appendix B test vectors for SHA-1 (8 digits there; we keep the last 6).
func TestTOTPVectors(t *testing.T) {
	secret := []byte("12345678901234567890")
	for _, c := range []struct {
		unix int64
		want string
	}{
		{59, "94287082"},
		{1111111109, "07081804"},
		{1111111111, "14050471"},
		{1234567890, "89005924"},
		{2000000000, "69279037"},
		{20000000000, "65353130"},
	} {
		got := TOTPCode(secret, TOTPStep(time.Unix(c.unix, 0)))
		if got != c.want[2:] {
			t.Errorf("t=%d: got %s, want %s", c.unix, got, c.want[2:])
		}
	}
}

func TestCheckTOTPWindow(t *testing.T) {
	secret, _ := NewTOTPSecret()
	now := time.Unix(1_800_000_000, 0)
	cur := TOTPStep(now)
	for d, want := range map[int64]bool{-2: false, -1: true, 0: true, 1: true, 2: false} {
		code := TOTPCode(secret, cur+d)
		step, ok := CheckTOTP(secret, code[:3]+" "+code[3:], now)
		if ok != want || (ok && step != cur+d) {
			t.Errorf("offset %d: ok=%v step=%d", d, ok, step)
		}
	}
	if _, ok := CheckTOTP(secret, "12345", now); ok {
		t.Error("5-digit code accepted")
	}
}

func TestSecretTextAndURI(t *testing.T) {
	secret := []byte("12345678901234567890")
	if got := SecretText(secret); got != "GEZD GNBV GY3T QOJQ GEZD GNBV GY3T QOJQ" {
		t.Errorf("SecretText = %q", got)
	}
	uri := TOTPURI("OpenCert Academy", "ana@example.com", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/OpenCert%20Academy:ana@example.com?") || !strings.Contains(uri, "secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ") {
		t.Errorf("URI = %q", uri)
	}
}

func TestRecoveryCodes(t *testing.T) {
	codes, hashes, err := NewRecoveryCodes()
	if err != nil || len(codes) != 10 || len(hashes) != 10 {
		t.Fatal(err, len(codes))
	}
	seen := map[string]bool{}
	for i, c := range codes {
		if len(c) != 11 || c[5] != '-' || !LooksLikeRecoveryCode(c) {
			t.Errorf("bad code %q", c)
		}
		if HashRecoveryCode(strings.ToLower(c)) != hashes[i] {
			t.Error("hash does not ignore case and dash")
		}
		if seen[c] {
			t.Error("duplicate code")
		}
		seen[c] = true
	}
	if LooksLikeRecoveryCode("123456") {
		t.Error("app code taken as recovery code")
	}
}

func TestSealer(t *testing.T) {
	s, _ := NewSealer([]byte("0123456789abcdef0123456789abcdef"))
	sealed, err := s.Seal([]byte("totp secret"), []byte("user:1"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Open(sealed, []byte("user:1")); err != nil || string(got) != "totp secret" {
		t.Fatal("round trip failed", err)
	}
	if _, err := s.Open(sealed, []byte("user:2")); err == nil {
		t.Fatal("opened with another user's binding")
	}
	other, _ := NewSealer([]byte("another secret of thirty-two by!"))
	if _, err := other.Open(sealed, []byte("user:1")); err == nil {
		t.Fatal("opened with another key")
	}
}
