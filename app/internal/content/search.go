package content

import (
	"sort"
	"strings"
	"unicode"
)

// fold lower-cases s and drops everything but letters and digits, so "AZ-900",
// "az 900" and "AZ900" compare equal.
func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// words splits s into lower-case words of letters and digits.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Search ranks exams for a free-text query: exam codes in any spelling
// ("AZ-900", "az900", "200-301", "SY0-801"), names ("Azure Fundamentals"),
// aliases and vendor names. Only exams accepted by keep are returned. The
// index is the registry itself (a few dozen entries), so no search engine is
// needed.
func (lib *Library) Search(q string, keep func(*Exam) bool) []*Exam {
	fq := fold(q)
	qw := words(q)
	if fq == "" {
		return nil
	}
	type hit struct {
		e     *Exam
		score int
	}
	var hits []hit
	for i := range lib.Registry.Exams {
		e := &lib.Registry.Exams[i]
		if keep != nil && !keep(e) {
			continue
		}
		codes := []string{fold(e.ID), fold(string(e.Code))}
		names := append([]string{e.Name}, e.Aliases...)
		best := 0
		for _, c := range codes {
			switch {
			case c == "":
			case c == fq:
				best = max(best, 100)
			case strings.HasPrefix(c, fq) && len(fq) >= 2:
				best = max(best, 80)
			case strings.Contains(c, fq) && len(fq) >= 3:
				best = max(best, 60)
			}
		}
		for _, n := range names {
			fn := fold(n)
			switch {
			case fn == fq:
				best = max(best, 90)
			case len(fq) >= 3 && strings.Contains(fn, fq):
				best = max(best, 50)
			}
			if len(qw) > 0 && allWords(qw, words(n)) {
				best = max(best, 40)
			}
		}
		if len(qw) > 0 && allWords(qw, words(e.Vendor+" "+e.Name+" "+strings.Join(e.Aliases, " "))) {
			best = max(best, 30)
		}
		if best > 0 {
			hits = append(hits, hit{e, best})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	// An exact code or name match hides loose word matches ("az-900" should
	// not also list AI-901 because "az" starts "Azure").
	var out []*Exam
	for _, h := range hits {
		if len(hits) > 0 && hits[0].score >= 90 && h.score < 50 {
			continue
		}
		out = append(out, h.e)
	}
	return out
}

// allWords reports whether every query word starts some word of the text.
func allWords(q, text []string) bool {
	for _, w := range q {
		ok := false
		for _, t := range text {
			if strings.HasPrefix(t, w) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}
