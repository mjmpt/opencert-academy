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

func TestMissingExplicitPath(t *testing.T) {
	l := newLinter(t)
	if _, _, err := l.Run([]string{"content/does-not-exist"}); !os.IsNotExist(err) {
		t.Fatalf("missing explicit path: %v", err)
	}
}

func TestMultiplePhrases(t *testing.T) {
	l := newLinter(t)
	found := l.Text("docs/a.md", "A SEAMLESS journey.")
	if len(found) != 2 || !strings.Contains(found[0].Rule, "SEAMLESS") || !strings.Contains(found[1].Rule, "journey") {
		t.Fatalf("got %v", found)
	}
}

func TestCandidateFilter(t *testing.T) {
	l := newLinter(t)
	for _, line := range []string{"seamleſs", "unlocKed", "UNLOCKED", "deep-dive", "game changer", "it is worth noting"} {
		if len(l.Text("docs/a.md", line)) == 0 {
			t.Errorf("missed %q", line)
		}
	}
	for _, pattern := range []string{"foo|bar", "[ab]c", "(one)?two", "雪"} {
		if requiredPrefix(pattern) != "" {
			t.Errorf("unsafe filter for %q", pattern)
		}
	}
}

func TestSplitSentenceBullets(t *testing.T) {
	l := newLinter(t)
	const broken = "- A\n- W\n- S\n-  \n- の\n- 設\n- 定\n- を\n- 見\n- る"
	if got := l.Text("content/example.md", broken); len(got) != 1 || !strings.Contains(got[0].Rule, "bullet characters") {
		t.Errorf("expected one broken list finding, got %v", got)
	}
	for _, text := range []string{"- A\n- B\n- C\n- D", "\x60\x60\x60text\n" + broken + "\n\x60\x60\x60"} {
		if got := l.Text("content/example.md", text); len(got) != 0 {
			t.Errorf("unexpected findings %v", got)
		}
	}
}
