package content

import "strings"

// NormalizeLang maps vendor or BCP-47 language codes to OpenCert Academy's
// canonical lowercase content/UI language codes:
//   - ar-SA (and ar-*) -> ar
//   - fr-FR (and fr-*) -> fr
//   - es-419, es-ES (and es-*) -> es
//   - pt, pt-BR -> pt-br
//   - zh, zh-Hans, zh-CN, zh-SG (and zh-Hans-*) -> zh-hans
//   - zh-Hant, zh-TW, zh-HK, zh-MO (and zh-Hant-*) -> zh-hant
//
// Matching is case-insensitive and treats underscores like hyphens. Unknown
// codes are returned lowercased and trimmed.
func NormalizeLang(code string) string {
	s := strings.ToLower(strings.TrimSpace(code))
	s = strings.ReplaceAll(s, "_", "-")
	if s == "" {
		return ""
	}
	switch s {
	case "zh", "zh-hans", "zh-cn", "zh-sg":
		return "zh-hans"
	case "zh-hant", "zh-tw", "zh-hk", "zh-mo":
		return "zh-hant"
	case "pt", "pt-br":
		return "pt-br"
	}
	if strings.HasPrefix(s, "zh-hans-") {
		return "zh-hans"
	}
	if strings.HasPrefix(s, "zh-hant-") {
		return "zh-hant"
	}
	if base, _, ok := strings.Cut(s, "-"); ok {
		switch base {
		case "en", "es", "fr", "de", "it", "pl", "ja", "ko", "ar", "id", "ru", "hi", "bn", "ur":
			return base
		}
	}
	return s
}

// OffersLang reports whether the vendor offers this exam in lang, comparing
// canonical normalized language codes against ExamLanguages.
func (e *Exam) OffersLang(lang string) bool {
	want := NormalizeLang(lang)
	if want == "" {
		return false
	}
	for _, raw := range e.ExamLanguages {
		if NormalizeLang(raw) == want {
			return true
		}
	}
	return false
}

// NormalizedLanguages returns the exam's ExamLanguages normalized to canonical
// codes, deduplicated while preserving their first appearance order.
func (e *Exam) NormalizedLanguages() []string {
	seen := map[string]bool{}
	var out []string
	for _, raw := range e.ExamLanguages {
		c := NormalizeLang(raw)
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// contentPathLang extracts the language directory segment from a slash-separated
// content path of the form "content/<vendor>/<exam>/<lang>/...". It returns ""
// if path does not have that shape.
func contentPathLang(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 4 && parts[0] == "content" {
		return parts[3]
	}
	return ""
}

// ActiveExamLanguages keeps the vendor's regional labels in the facts panel.
func (e *Exam) ActiveExamLanguages() []string {
	var active []string
	for _, raw := range e.ExamLanguages {
		if e.ArchivedLanguages[NormalizeLang(raw)] == "" {
			active = append(active, raw)
		}
	}
	return active
}

// ActiveCourseLangs filters discovery only. Keep the complete CourseLangs
// for bookmarked lessons, offline copies and saved practice attempts.
func (lib *Library) ActiveCourseLangs(id string) []string {
	e := lib.Exam(id)
	if e == nil {
		return nil
	}
	var active []string
	for _, lang := range lib.CourseLangs(id) {
		if e.ArchivedLanguages[lang] == "" {
			active = append(active, lang)
		}
	}
	return active
}
