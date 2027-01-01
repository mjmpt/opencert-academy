package content

import (
	"fmt"
	"sort"
	"strings"
)

// CheckCoverage runs on complete course trees (including a selection made by
// -exam). Look up exact language variants: the reader's English fallback
// would otherwise mask missing files.
func (lib *Library) CheckCoverage() []Problem {
	var out []Problem
	add := func(path, msg string) { out = append(out, Problem{Path: path, Msg: msg}) }
	type pair struct{ exam, lang string }
	courses := map[pair]string{}
	for _, in := range lib.introList {
		courses[pair{in.Exam, in.Lang}] = in.Path
	}
	for _, l := range lib.Lessons {
		if l.Status != "retired" {
			courses[pair{l.Exam, l.Lang}] = l.Path
		}
	}
	for _, q := range lib.Questions {
		if q.Status != "retired" {
			courses[pair{q.Exam, q.Lang}] = q.Path
		}
	}
	for key, path := range courses {
		exam, lang := key.exam, key.lang
		e := lib.Exam(exam)
		if e == nil {
			continue
		}
		in := lib.intros[exam+"/"+lang]
		if in == nil {
			add(path, fmt.Sprintf("missing %s introduction for %s", lang, exam))
		} else {
			if strings.TrimSpace(in.Audience) == "" || strings.TrimSpace(in.Goal) == "" || len(in.Topics) == 0 || in.HTML == "" {
				add(in.Path, "incomplete course introduction")
			}
			if lang != "en" {
				if en := lib.intros[exam+"/en"]; en != nil && (in.Summary == en.Summary || in.Audience == en.Audience || in.Goal == en.Goal || in.HTML == en.HTML) {
					add(in.Path, "introduction contains an untranslated English field")
				}
				for _, d := range e.Domains {
					if strings.TrimSpace(in.DomainNames[d.ID]) == "" {
						add(in.Path, "missing translated domain name for "+d.ID)
					}
				}
			}
		}
		if lang == "en" {
			continue
		}
		for _, l := range lib.lessonsByExam[exam] {
			if l.Lang != "en" || l.Status == "retired" {
				continue
			}
			tr := lib.Lesson(exam, l.ID, lang)
			if tr == nil || tr.Lang != lang || tr.Status == "retired" || tr.HTML == "" || tr.HTML == l.HTML {
				add(path, fmt.Sprintf("missing or untranslated %s lesson %s", lang, l.ID))
			}
		}
		for _, q := range append(lib.QuestionPool(exam, true), lib.SavedQuestions(exam)...) {
			tr := lib.Question(q.ID, lang)
			if tr == nil || tr.Lang != lang || tr.Exam != exam || tr.Status != q.Status || tr.Type != q.Type || tr.Question == q.Question {
				add(path, fmt.Sprintf("missing or inconsistent %s question %s", lang, q.ID))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path == out[j].Path {
			return out[i].Msg < out[j].Msg
		}
		return out[i].Path < out[j].Path
	})
	return out
}
