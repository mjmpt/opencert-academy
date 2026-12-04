package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/auth"
)

func TestProfiles(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	if _, err := st.CreateProfile(ctx, "  ", "en"); err != ErrBadName {
		t.Errorf("blank name: got %v", err)
	}
	if _, err := st.CreateProfile(ctx, strings.Repeat("x", MaxNameLen+1), "en"); err != ErrBadName {
		t.Errorf("long name: got %v", err)
	}
	zoe, err := st.CreateProfile(ctx, "Zoe", "pt-br")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateProfile(ctx, "ana", "en"); err != nil {
		t.Fatal(err)
	}
	// An online account must not show up in the profile list.
	if _, err := st.CreateUser(ctx, "online@example.com", "x", "en"); err != nil {
		t.Fatal(err)
	}
	if !IsProfile(zoe) || zoe.Name != "Zoe" || zoe.Lang != "pt-br" || !zoe.EmailVerified || zoe.TermsVersion != ProfileTerms {
		t.Errorf("profile fields: %+v", zoe)
	}
	if auth.CheckPassword("", zoe.PasswordHash) || auth.CheckPassword(profileNoPassword, zoe.PasswordHash) {
		t.Error("a password matched a local profile")
	}
	list, err := st.Profiles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "ana" || list[1].Name != "Zoe" {
		t.Errorf("profiles: %d, want ana then Zoe", len(list))
	}
}
