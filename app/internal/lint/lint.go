// Package lint is the Go port of tools/style/lint.ps1. Both read the same
// tools/style/banned.txt, so the rules stay in one place.
package lint

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Exempt files quote the rules themselves and would always trip them.
var Exempt = map[string]bool{"docs/style-guide.md": true}

var DefaultPaths = []string{"content", "docs", "data", "CLAUDE.md", "MEMORY.md"}

type Finding struct {
	Path string
	Line int
	Rule string
	Text string
}

func (f Finding) String() string { return fmt.Sprintf("%s:%d: %s: %s", f.Path, f.Line, f.Rule, f.Text) }

type Linter struct {
	Root   string
	banned []*regexp.Regexp
}

var (
	bullet    = regexp.MustCompile(`^\s*([-*+]|\d+\.)\s+`)
	spacedDsh = regexp.MustCompile(`\S\s-\s\S`)
	exclaim   = regexp.MustCompile(`!(\s|$)`)
	imageMD   = regexp.MustCompile(`^\s*!\[`)
)

// New loads the banned phrase list from root/tools/style/banned.txt.
func New(root string) (*Linter, error) {
	l := &Linter{Root: root}
	f, err := os.Open(filepath.Join(root, "tools", "style", "banned.txt"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		re, err := regexp.Compile("(?i)" + line)
		if err != nil {
			return nil, fmt.Errorf("banned.txt: %q: %w", line, err)
		}
		l.banned = append(l.banned, re)
	}
	return l, sc.Err()
}

// Run lints the given paths (files or folders, relative to Root). With no paths
// it lints DefaultPaths. It returns the findings and the number of files read.
func (l *Linter) Run(paths []string) ([]Finding, int, error) {
	if len(paths) == 0 {
		paths = DefaultPaths
	}
	var out []Finding
	files := 0
	for _, p := range paths {
		full := p
		if !filepath.IsAbs(full) {
			full = filepath.Join(l.Root, p)
		}
		st, err := os.Stat(full)
		if os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, files, err
		}
		if !st.IsDir() {
			found, err := l.File(full)
			if err != nil {
				return nil, files, err
			}
			files++
			out = append(out, found...)
			continue
		}
		err = filepath.WalkDir(full, func(fp string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && skipDir(l.Root, fp) {
				return filepath.SkipDir
			}
			if d.IsDir() || !lintable(fp) {
				return nil
			}
			found, err := l.File(fp)
			if err != nil {
				return err
			}
			files++
			out = append(out, found...)
			return nil
		})
		if err != nil {
			return nil, files, err
		}
	}
	return out, files, nil
}

// skipDir leaves out folders that hold copies of vendor pages
// (data/freshness: snapshots and reports from `oca freshness`). That text is
// not ours, so our writing rules do not apply to it.
func skipDir(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && filepath.ToSlash(rel) == "data/freshness"
}

func lintable(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".md", ".yaml", ".yml", ".txt":
		return true
	}
	return false
}

// File lints one file.
func (l *Linter) File(path string) ([]Finding, error) {
	rel, err := filepath.Rel(l.Root, path)
	if err != nil {
		rel = path
	}
	rel = filepath.ToSlash(rel)
	if Exempt[rel] {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return l.Text(rel, string(raw)), nil
}

// Text lints file contents. rel decides which rules apply (content/ gets the
// exclamation mark rule, .md files get code fence handling).
func (l *Linter) Text(rel, text string) []Finding {
	isMD := strings.EqualFold(filepath.Ext(rel), ".md")
	isContent := strings.HasPrefix(rel, "content")
	text = strings.TrimPrefix(text, "\xef\xbb\xbf")
	var out []Finding
	inFence := false
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if isMD && strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence || strings.HasSuffix(trimmed, "lint-ignore") {
			continue
		}
		if !isMD && strings.HasPrefix(trimmed, "#") {
			continue
		}
		add := func(rule string) { out = append(out, Finding{rel, i + 1, rule, trimmed}) }
		if strings.ContainsRune(line, rune(0x2014)) {
			add("em dash")
		}
		if strings.ContainsRune(line, rune(0x2013)) {
			add("en dash")
		}
		if strings.ContainsRune(line, rune(0x2026)) {
			add("ellipsis character")
		}
		body := bullet.ReplaceAllString(line, "")
		if spacedDsh.MatchString(body) {
			add("spaced hyphen used as a dash")
		}
		if isContent && exclaim.MatchString(body) && !imageMD.MatchString(body) {
			add("exclamation mark")
		}
		for _, re := range l.banned {
			if m := re.FindString(line); m != "" {
				add(fmt.Sprintf("banned phrase '%s'", m))
			}
		}
	}
	return out
}
