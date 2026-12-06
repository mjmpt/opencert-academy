package web

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/store"
)

func newMinimalAdminEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	reg := `exams:
  - id: ex-1
    vendor: testv
    name: Example Exam
    version: "v1"
    exam_languages: [en, ja, pt-BR]
    domains:
      - id: ex1-1
        name: Domain One
        weight: "100%"
        objectives:
          - { id: ex1-1.1, name: Obj One }
`
	enQ := `id: ex1-q-0001
exam: ex-1
exam_version: "v1"
objective_ids: [ex1-1.1]
type: single
origin: human
lang: en
question: English stem text?
options:
  - { id: a, text: "A" }
  - { id: b, text: "B" }
  - { id: c, text: "C" }
answer: [a]
explanation:
  correct: Because.
  wrong: { b: No., c: No. }
sources:
  - { url: "https://learn.microsoft.com/x", title: "T", checked: 2026-11-21 }
status: published
review:
  expert: { by: "A", date: 2026-11-21 }
  second: { by: "B", date: 2026-11-21 }
`
	jaQ := `id: ex1-q-0001
exam: ex-1
lang: ja
question: 日本語の問題文ですか？
options:
  - { id: a, text: "A" }
  - { id: b, text: "B" }
  - { id: c, text: "C" }
explanation:
  correct: 正解です。
  wrong: { b: 違います。, c: 違います。 }
`
	ptQ := `id: ex1-q-0001
exam: ex-1
lang: pt-br
question: Texto da pergunta em português?
options:
  - { id: a, text: "A" }
  - { id: b, text: "B" }
  - { id: c, text: "C" }
explanation:
  correct: Porque sim.
  wrong: { b: Não., c: Não. }
`
	files := map[string]string{
		"data/exam-registry.yaml":                    reg,
		"content/testv/ex-1/en/questions/q1.yaml":    enQ,
		"content/testv/ex-1/ja/questions/q1.yaml":    jaQ,
		"content/testv/ex-1/pt-br/questions/q1.yaml": ptQ,
	}
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lib, err := content.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	mm := &memMail{}
	cfg := Config{
		BaseURL:     "http://example.test",
		Private:     true,
		AllowDrafts: true,
		Allowlist:   map[string]bool{"ana@example.com": true},
		Secret:      []byte("0123456789abcdef0123456789abcdef"),
		Admins:      map[string]bool{"ana@example.com": true},
	}
	srv, err := New(cfg, lib, st, mm, breachList{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &env{t, ts, mm, st, lib}
}

func TestAdminReportsLoadsReportedLanguage(t *testing.T) {
	e := newMinimalAdminEnv(t)
	ana := e.client()
	ana.signupAndVerify("ana@example.com", anaPW)
	ana.login("ana@example.com", anaPW)
	enableTOTP(t, ana)

	ctx := context.Background()
	// 1. Report in Japanese -> must load ja question & ja file path.
	if err := e.st.AddReport(ctx, "ex1-q-0001", "ja", 0, "JA typo"); err != nil {
		t.Fatal(err)
	}
	// 2. Report with non-normalized pt-BR -> must normalize and load pt-br file.
	if err := e.st.AddReport(ctx, "ex1-q-0001", "pt-BR", 0, "PT typo"); err != nil {
		t.Fatal(err)
	}
	// 3. Report in a language with no translation -> must fall back to English.
	if err := e.st.AddReport(ctx, "ex1-q-0001", "de", 0, "DE fallback"); err != nil {
		t.Fatal(err)
	}
	// 4. Report with empty language -> must fall back to English.
	if err := e.st.AddReport(ctx, "ex1-q-0001", "", 0, "Empty lang fallback"); err != nil {
		t.Fatal(err)
	}

	resp, body := ana.get("/en/admin/reports/")
	if resp.StatusCode != 200 {
		t.Fatalf("admin reports status = %d", resp.StatusCode)
	}
	for _, want := range []string{
		"content/testv/ex-1/ja/questions/q1.yaml",
		"日本語の問題文ですか？",
		"content/testv/ex-1/pt-br/questions/q1.yaml",
		"Texto da pergunta em português?",
		"content/testv/ex-1/en/questions/q1.yaml",
		"English stem text?",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("admin reports body missing %q", want)
		}
	}
}
