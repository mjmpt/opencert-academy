package store

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Open pins the database files to 0600: the database holds password hashes
// and sealed TOTP secrets, so a loose process umask must not expose it.
func TestOpenPinsFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file modes do not apply on Windows")
	}
	// Create the file world-readable first, the way a loose umask would,
	// then check that Open tightens it.
	path := filepath.Join(t.TempDir(), "perm.db")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("database mode = %o, want 600", got)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if info, err := os.Stat(path + suffix); err == nil {
			if got := info.Mode().Perm(); got != 0o600 {
				t.Errorf("%s%s mode = %o, want 600", path, suffix, got)
			}
		}
	}
}
