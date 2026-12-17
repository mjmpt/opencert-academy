package main

import "testing"

func TestStaticURLs(t *testing.T) {
	for _, base := range []string{"", "/opencert-academy", "/courses/preview"} {
		if err := validateStaticURLs(base, "https://github.com/example/repo"); err != nil {
			t.Error(err)
		}
	}
	for _, base := range []string{"//host", "/a/../b", "/%2fhost", "/a\nb", "/a\\b", "/a&b"} {
		if validateStaticURLs(base, "") == nil {
			t.Errorf("accepted base %q", base)
		}
	}
	for _, repo := range []string{"http://example.org", "https://", "https://user@example.org/path", "https://example.org/\nField: text", "https://example.org/?key=x", "https://example.org/#path"} {
		if validateStaticURLs("", repo) == nil {
			t.Errorf("accepted repo %q", repo)
		}
	}
}
