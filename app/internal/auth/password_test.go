package auth

import (
	"strings"
	"testing"
	"time"
)

func TestHashAndCheck(t *testing.T) {
	h, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("unexpected format %q", h)
	}
	if !CheckPassword("correct horse battery staple", h) {
		t.Fatal("right password rejected")
	}
	if CheckPassword("correct horse battery stapl", h) {
		t.Fatal("wrong password accepted")
	}
	h2, _ := HashPassword("correct horse battery staple")
	if h == h2 {
		t.Fatal("salt not random")
	}
}

func TestCheckRejectsHostileParameters(t *testing.T) {
	salt := "c2FsdHNhbHRzYWx0c2FsdA"                     // 16 bytes
	key := "a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2V5a2U" // 32 bytes
	for _, enc := range []string{
		"$argon2id$v=19$m=4194304,t=2,p=1$" + salt + "$" + key, // 4 GiB memory
		"$argon2id$v=19$m=19456,t=1000,p=1$" + salt + "$" + key,
		"$argon2id$v=19$m=19456,t=2,p=0$" + salt + "$" + key,
		"$argon2id$v=19$m=19456,t=2,p=1$" + salt + "$" + "a2V5",
		"$argon2i$v=19$m=19456,t=2,p=1$" + salt + "$" + key,
		"garbage",
	} {
		if CheckPassword("anything", enc) {
			t.Errorf("accepted %q", enc)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if ValidatePassword("short") != ErrPasswordShort {
		t.Error("short password accepted")
	}
	if ValidatePassword(strings.Repeat("x", MaxPasswordLen+1)) != ErrPasswordLong {
		t.Error("long password accepted")
	}
	for _, ok := range []string{"twelve chars 1", "Senha-forte-2026", "密码安全测试用的口令很长 9!"} {
		if err := ValidatePassword(ok); err != nil {
			t.Errorf("valid password %q rejected: %v", ok, err)
		}
	}
	cases := map[string][]string{
		"eleven ch 1":           {RuleLength},
		"no digits here at all": {RuleDigit},
		"nosymbols12345":        {RuleSymbol},
		"123456789012!":         {RuleLetter},
		"abc":                   {RuleLength, RuleDigit, RuleSymbol},
	}
	for pw, want := range cases {
		if got := FailedRules(pw); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("FailedRules(%q) = %v, want %v", pw, got, want)
		}
		if ValidatePassword(pw) == nil {
			t.Errorf("weak password %q accepted", pw)
		}
	}
}

// BenchmarkCheckPassword is the CPU cost of one sign-in attempt; it sets how
// many sign-ins per second one core can take (see docs/load-test.md).
func BenchmarkCheckPassword(b *testing.B) {
	h, _ := HashPassword("correct horse battery staple")
	for i := 0; i < b.N; i++ {
		CheckPassword("correct horse battery staple", h)
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter()
	for i := 0; i < 3; i++ {
		if !l.Allow("k", 3, time.Minute) {
			t.Fatalf("call %d refused", i+1)
		}
	}
	if l.Allow("k", 3, time.Minute) {
		t.Fatal("fourth call allowed")
	}
	if !l.Allow("other", 3, time.Minute) {
		t.Fatal("keys are not independent")
	}
}
