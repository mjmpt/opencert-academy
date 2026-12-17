package content

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeLang(t *testing.T) {
	if !ContentLanguages["pl"] {
		t.Fatal("Polish is missing from the content language allowlist")
	}
	cases := map[string]string{
		"en":         "en",
		"EN":         "en",
		"en-US":      "en",
		"ar":         "ar",
		"ar-SA":      "ar",
		"AR-sa":      "ar",
		"fr":         "fr",
		"fr-FR":      "fr",
		"es":         "es",
		"es-419":     "es",
		"es-ES":      "es",
		"ES-es":      "es",
		"pt":         "pt-br",
		"pt-BR":      "pt-br",
		"PT_br":      "pt-br",
		"zh":         "zh-hans",
		"zh-Hans":    "zh-hans",
		"ZH-HANS":    "zh-hans",
		"zh-CN":      "zh-hans",
		"zh-Hans-CN": "zh-hans",
		"zh-Hant":    "zh-hant",
		"zh-hant":    "zh-hant",
		"zh-TW":      "zh-hant",
		"zh-Hant-TW": "zh-hant",
		"ja":         "ja",
		"ja-JP":      "ja",
		"ko":         "ko",
		"de":         "de",
		"id":         "id",
		"it":         "it",
		"pl":         "pl",
		"pl-PL":      "pl",
		"PL_pl":      "pl",
		"ru":         "ru",
		"  pt-BR  ":  "pt-br",
		"":           "",
		"th":         "th",
	}
	for in, want := range cases {
		if got := NormalizeLang(in); got != want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExamOffersLangAndNormalizedLanguages(t *testing.T) {
	e := &Exam{
		ID:            "test-1",
		ExamLanguages: []string{"en", "ar-SA", "fr-FR", "es-419", "es-ES", "pt-BR", "zh-Hans", "zh-Hant"},
	}
	for _, want := range []string{"en", "ar", "ar-SA", "fr", "es", "pt-br", "pt", "zh-hans", "zh", "zh-hant"} {
		if !e.OffersLang(want) {
			t.Errorf("OffersLang(%q) = false, want true", want)
		}
	}
	for _, nope := range []string{"ja", "ko", "de", "ru", ""} {
		if e.OffersLang(nope) {
			t.Errorf("OffersLang(%q) = true, want false", nope)
		}
	}
	wantNorm := []string{"en", "ar", "fr", "es", "pt-br", "zh-hans", "zh-hant"}
	if got := e.NormalizedLanguages(); !reflect.DeepEqual(got, wantNorm) {
		t.Errorf("NormalizedLanguages() = %v, want %v", got, wantNorm)
	}
}

func writeLibWithLangs(t *testing.T, examLangs string, files map[string]string) *Library {
	t.Helper()
	dir := t.TempDir()
	reg := `exams:
  - id: ex-1
    vendor: V
    name: Example
    version: "v1"
    exam_languages: [` + examLangs + `]
    domains:
      - id: ex1-1
        name: One
        weight: "100%"
        objectives:
          - { id: ex1-1.1, name: First }
`
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data", "exam-registry.yaml"), []byte(reg), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		p := filepath.Join(dir, "content", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lib, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

const goodLessonEN = `---
id: ex-l-1
exam: ex-1
exam_version: "v1"
objective_ids: [ex1-1.1]
lang: en
title: Example Lesson
origin: human
sources:
  - { url: "https://learn.microsoft.com/x", title: "T", checked: 2026-11-21 }
status: draft
---

## Overview

This is a short lesson body.
`

const goodIntroEN = `---
exam: ex-1
lang: en
level: foundational
summary: Example course summary.
origin: human
sources:
  - { url: "https://learn.microsoft.com/x", title: "T", checked: 2026-11-21 }
status: draft
---

What to expect in this course.
`

func TestCheckEnforcesExamLanguages(t *testing.T) {
	// Registry uses raw vendor codes that normalize to en, ar, fr, es, pt-br, zh-hans, zh-hant.
	examLangs := "en, ar-SA, fr-FR, es-419, pt, zh, zh-Hant"

	ptQ := strings.Replace(goodQ, "lang: en", "lang: pt-br", 1)
	arL := strings.Replace(goodLessonEN, "lang: en", "lang: ar", 1)
	zhIntro := strings.Replace(goodIntroEN, "lang: en", "lang: zh-hans", 1)
	lib := writeLibWithLangs(t, examLangs, map[string]string{
		"v/ex-1/en/questions/q1.yaml":    goodQ,
		"v/ex-1/pt-br/questions/q1.yaml": ptQ,
		"v/ex-1/en/lessons/l1.md":        goodLessonEN,
		"v/ex-1/ar/lessons/l1.md":        arL,
		"v/ex-1/en/intro.md":             goodIntroEN,
		"v/ex-1/zh-hans/intro.md":        zhIntro,
	})
	if probs := lib.Check(); len(probs) != 0 {
		t.Fatalf("offered languages should pass, got: %v", probs)
	}

	// Now add content in languages that are valid ContentLanguages (ja, de, ko)
	// but NOT offered for ex-1 in the registry.
	jaQ := strings.Replace(goodQ, "lang: en", "lang: ja", 1)
	deL := strings.Replace(goodLessonEN, "lang: en", "lang: de", 1)
	koIntro := strings.Replace(goodIntroEN, "lang: en", "lang: ko", 1)
	libBad := writeLibWithLangs(t, examLangs, map[string]string{
		"v/ex-1/en/questions/q1.yaml": goodQ,
		"v/ex-1/ja/questions/q1.yaml": jaQ,
		"v/ex-1/en/lessons/l1.md":     goodLessonEN,
		"v/ex-1/de/lessons/l1.md":     deL,
		"v/ex-1/en/intro.md":          goodIntroEN,
		"v/ex-1/ko/intro.md":          koIntro,
	})
	probs := libBad.Check()
	wantPaths := map[string]bool{
		"content/v/ex-1/ja/questions/q1.yaml": false,
		"content/v/ex-1/de/lessons/l1.md":     false,
		"content/v/ex-1/ko/intro.md":          false,
	}
	for _, p := range probs {
		if strings.Contains(p.Msg, "is not offered for exam") {
			if _, ok := wantPaths[p.Path]; ok {
				wantPaths[p.Path] = true
			}
		}
	}
	for path, seen := range wantPaths {
		if !seen {
			t.Errorf("expected unoffered-language error for %s, got problems: %v", path, probs)
		}
	}
}

func TestReadingMinutesCJK(t *testing.T) {
	t.Run("empty and short", func(t *testing.T) {
		if got := readingMinutes(""); got != 1 {
			t.Errorf("empty = %d, want 1", got)
		}
		if got := readingMinutes("hello world"); got != 1 {
			t.Errorf("short EN = %d, want 1", got)
		}
	})

	t.Run("english prose", func(t *testing.T) {
		body := strings.Repeat("word ", 600) // 600 / 120 = 5 min
		if got := readingMinutes(body); got != 5 {
			t.Errorf("600 EN words = %d, want 5", got)
		}
	})

	t.Run("unspaced japanese", func(t *testing.T) {
		// 10 CJK chars ("クラウドサービスです") + 1 CJK punct ("。") repeated 160 times = 1600 CJK chars.
		// At 400 CJK chars/min => 4 min. Punctuation must not count as Latin words.
		body := strings.Repeat("クラウドサービスです。", 160)
		if got := readingMinutes(body); got != 4 {
			t.Errorf("1600 JA chars = %d, want 4", got)
		}
	})

	t.Run("unspaced chinese", func(t *testing.T) {
		// 10 Han chars repeated 200 times = 2000 Han chars => 2000 / 400 = 5 min.
		body := strings.Repeat("云计算架构与安全管理，", 200)
		if got := readingMinutes(body); got != 5 {
			t.Errorf("2000 ZH chars = %d, want 5", got)
		}
	})

	t.Run("mixed CJK and English terms", func(t *testing.T) {
		// 1200 CJK chars (3 min) + 240 English words (2 min) = 5 min.
		cjkPart := strings.Repeat("仮想マシンを作成します。", 120)     // 10 CJK chars * 120 = 1200
		enPart := strings.Repeat("Azure CLI command ", 80) // 3 words * 80 = 240
		if got := readingMinutes(cjkPart + "\n" + enPart); got != 5 {
			t.Errorf("mixed CJK+EN = %d, want 5", got)
		}
	})

	t.Run("loadLesson uses CJK reading time", func(t *testing.T) {
		jaBody := strings.Repeat("クラウドの責任共有モデルを理解します。", 100) // 19 CJK chars * 100 = 1900 -> ~5 min
		lesson := "---\nid: ex-l-1\nexam: ex-1\nexam_version: \"v1\"\nobjective_ids: [ex1-1.1]\nlang: ja\ntitle: テスト\norigin: human\nsources:\n  - { url: \"https://learn.microsoft.com/x\", title: \"T\", checked: 2026-11-21 }\nstatus: draft\n---\n\n" + jaBody + "\n"
		lib := writeLibWithLangs(t, "en, ja", map[string]string{
			"v/ex-1/en/lessons/l1.md": goodLessonEN,
			"v/ex-1/ja/lessons/l1.md": lesson,
		})
		l := lib.Lesson("ex-1", "ex-l-1", "ja")
		if l == nil || l.Lang != "ja" {
			t.Fatalf("ja lesson not loaded: %+v", l)
		}
		if l.Minutes != 5 {
			t.Errorf("ja lesson Minutes = %d, want 5", l.Minutes)
		}
	})
}

func TestCoverageRequiresCompleteTranslations(t *testing.T) {
	lib := writeLibWithLangs(t, "en, es", map[string]string{
		"v/ex-1/en/intro.md":         goodIntroEN,
		"v/ex-1/en/lessons/first.md": goodLessonEN,
		"v/ex-1/en/questions/q.yaml": goodQ,
		"v/ex-1/es/intro.md":         strings.Replace(goodIntroEN, "lang: en", "lang: es", 1),
	})
	var msgs []string
	for _, p := range lib.CheckCoverage() {
		msgs = append(msgs, p.Msg)
	}
	for _, part := range []string{"untranslated English field", "domain name", "es lesson", "es question"} {
		if !strings.Contains(strings.Join(msgs, "\n"), part) {
			t.Errorf("missing %q in %v", part, msgs)
		}
	}
}
