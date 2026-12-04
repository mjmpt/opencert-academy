package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newLinter(t *testing.T) *Linter {
	t.Helper()
	root, _ := filepath.Abs(filepath.Join("..", "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "tools", "style", "banned.txt")); err != nil {
		t.Skip("project root not found")
	}
	l, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// The fixture used by lint.ps1 must fail here too.
func TestFixtureFails(t *testing.T) {
	l := newLinter(t)
	found, err := l.File(filepath.Join(l.Root, "tools", "style", "testdata", "bad.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(found) < 3 {
		t.Fatalf("expected several findings in bad.md, got %v", found)
	}
}

func TestRepositoryIsClean(t *testing.T) {
	l := newLinter(t)
	found, files, err := l.Run(nil)
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("no files linted")
	}
	for _, f := range found {
		t.Errorf("%s", f)
	}
}

func TestRules(t *testing.T) {
	l := newLinter(t)
	cases := []struct {
		rel, text, rule string
	}{
		{"docs/a.md", "A pause — then more.", "em dash"},
		{"docs/a.md", "Pages 3–5.", "en dash"},
		{"docs/a.md", "Wait…", "ellipsis"},
		{"docs/a.md", "This is it - really.", "spaced hyphen"},
		{"content/a.md", "Great!", "exclamation"},
		{"docs/a.md", "Let's dive into storage.", "banned phrase"},
		{"docs/a.md", "A seamless move.", "banned phrase"},
	}
	for _, c := range cases {
		found := l.Text(c.rel, c.text)
		ok := false
		for _, f := range found {
			if strings.Contains(f.Rule, c.rule) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%q: want rule %q, got %v", c.text, c.rule, found)
		}
	}
}

func TestAllowed(t *testing.T) {
	l := newLinter(t)
	clean := []struct{ rel, text string }{
		{"docs/a.md", "- a list bullet is fine"},
		{"docs/a.md", "1. numbered item"},
		{"docs/a.md", "```\nrm -rf - x\n```"},
		{"docs/a.md", "Great! but docs allow it"},
		{"content/a.md", "![diagram](x.svg)"},
		{"data/a.yaml", "# a comment - with a dash"},
		{"docs/a.md", "quoted rule - kept lint-ignore"},
		{"docs/a.md", "x != y is code"},
	}
	for _, c := range clean {
		if found := l.Text(c.rel, c.text); len(found) > 0 {
			t.Errorf("%q should be clean, got %v", c.text, found)
		}
	}
}
