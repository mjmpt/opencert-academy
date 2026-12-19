package main

import "testing"

func TestPagesSpace(t *testing.T) {
	for size, want := range map[int64]string{
		590_860_000:   "GitHub Pages estimate: 409.1 MB left of 1 GB",
		1_000_000_000: "GitHub Pages estimate: 0.0 MB left of 1 GB",
		1_001_900_000: "GitHub Pages estimate: 1.9 MB over the 1 GB site limit",
	} {
		if got := pagesSpace(size); got != want {
			t.Errorf("pagesSpace(%d) = %q, want %q", size, got, want)
		}
	}
}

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
