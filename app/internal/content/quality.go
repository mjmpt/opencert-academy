package content

import (
	"sort"
	"strings"
	"time"
)

type Quality struct {
	Checked    string             `json:"checked"`
	Version    string             `json:"version"`
	Retirement string             `json:"retirement"`
	Sources    []string           `json:"sources"`
	Languages  []string           `json:"languages"`
	Lessons    int                `json:"lessons"`
	Questions  int                `json:"questions"`
	Reviewed   int                `json:"reviewed"`
	LastReview string             `json:"lastReview"`
	Objectives []QualityObjective `json:"objectives"`
	Parity     QualityParity      `json:"parity"`
}

type QualityObjective struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Domain    string `json:"domain"`
	Lessons   int    `json:"lessons"`
	Questions int    `json:"questions"`
	Labs      int    `json:"labs"`
	Projects  int    `json:"projects"`
}

type QualityParity struct {
	Lessons   int `json:"lessons"`
	Questions int `json:"questions"`
	Labs      int `json:"labs"`
}

// CourseQuality reports public, language-specific coverage without using the
// fallback records returned by Course or LessonsFor.
func CourseQuality(lib *Library, exam, lang string) Quality {
	out := Quality{Sources: []string{}, Languages: []string{}, Objectives: []QualityObjective{}}
	if lib == nil {
		return out
	}
	var e *Exam
	for i := range lib.Registry.Exams {
		if lib.Registry.Exams[i].ID == exam {
			e = &lib.Registry.Exams[i]
			break
		}
	}
	if e == nil {
		return out
	}
	out.Checked, out.Version, out.Retirement = string(e.Checked), e.Version, string(e.Retirement)
	for _, d := range e.Domains {
		if len(d.Objectives) == 0 {
			out.Objectives = append(out.Objectives, QualityObjective{ID: d.ID, Name: d.Name, Domain: d.ID})
		}
		for _, o := range d.Objectives {
			out.Objectives = append(out.Objectives, QualityObjective{ID: o.ID, Name: o.Name, Domain: d.ID})
		}
	}
	idx := map[string]int{}
	for i, o := range out.Objectives {
		idx[o.ID] = i
	}
	langs, sources := map[string]bool{}, map[string]bool{}
	for _, u := range e.Sources {
		if strings.TrimSpace(u) != "" {
			sources[u] = true
		}
	}
	englishL, englishQ := map[string]*Lesson{}, map[string]*Question{}
	lessonByID, questionByID := map[string]*Lesson{}, map[string]*Question{}
	for _, l := range lib.Lessons {
		if l.Exam != exam || l.Status == "retired" {
			continue
		}
		langs[l.Lang] = true
		if l.Lang == "en" {
			englishL[l.ID] = l
		}
		if l.Lang == lang {
			out.Lessons++
			lessonByID[l.ID] = l
		}
		if l.Lang == lang && reviewedQuality(l.Review) {
			out.Reviewed++
			takeReviewDate(&out.LastReview, l.Review)
		}
	}
	for _, q := range lib.Questions {
		if q.Exam != exam || q.SavedAttemptsOnly || q.Status == "retired" || q.Status == "needs-recheck" {
			continue
		}
		langs[q.Lang] = true
		if q.Lang == "en" {
			englishQ[q.ID] = q
		}
		if q.Lang == lang {
			out.Questions++
			questionByID[q.ID] = q
		}
		if q.Lang == lang && reviewedQuality(q.Review) {
			out.Reviewed++
			takeReviewDate(&out.LastReview, q.Review)
		}
	}
	for l := range langs {
		out.Languages = append(out.Languages, l)
	}
	sort.Strings(out.Languages)
	for s := range sources {
		out.Sources = append(out.Sources, s)
	}
	sort.Strings(out.Sources)
	labIDs := map[string]map[string]bool{}
	for _, l := range lessonByID {
		seen := map[string]bool{}
		for _, id := range l.ObjectiveIDs {
			if parent := qualityParent(lib, idx, id); parent != "" {
				if seen[parent] {
					continue
				}
				seen[parent] = true
				i := idx[parent]
				out.Objectives[i].Lessons++
				if labIDs[parent] == nil {
					labIDs[parent] = map[string]bool{}
				}
				for _, lab := range l.Labs {
					if lab.ID != "" {
						labIDs[parent][lab.ID] = true
					}
				}
			}
		}
	}
	for id, labs := range labIDs {
		if i, ok := idx[id]; ok {
			out.Objectives[i].Labs = len(labs)
		}
	}
	for _, q := range questionByID {
		seen := map[string]bool{}
		for _, id := range q.ObjectiveIDs {
			if parent := qualityParent(lib, idx, id); parent != "" {
				if seen[parent] {
					continue
				}
				seen[parent] = true
				i := idx[parent]
				out.Objectives[i].Questions++
			}
		}
	}
	if lang != "en" {
		for id, l := range lessonByID {
			if en := englishL[id]; en != nil && sameIDs(l.ObjectiveIDs, en.ObjectiveIDs) {
				out.Parity.Lessons++
				out.Parity.Labs += matchingLabs(l, en)
			}
		}
		for id, q := range questionByID {
			if en := englishQ[id]; en != nil && sameIDs(q.ObjectiveIDs, en.ObjectiveIDs) {
				out.Parity.Questions++
			}
		}
	}
	return out
}

func qualityParent(lib *Library, idx map[string]int, id string) string {
	if _, ok := idx[id]; ok {
		return id
	}
	parent := lib.ObjectiveOf(id)
	if _, ok := idx[parent]; ok {
		return parent
	}
	return ""
}

func reviewedQuality(r Review) bool {
	var date string
	takeReviewDate(&date, r)
	return date != ""
}
func takeReviewDate(dst *string, r Review) {
	for _, review := range []Reviewer{r.Expert, r.Second} {
		d := string(review.Date)
		if _, err := time.Parse("2006-01-02", d); err == nil && strings.TrimSpace(review.By) != "" && d > *dst {
			*dst = d
		}
	}
}
func matchingLabs(a, b *Lesson) int {
	have := map[string]bool{}
	for _, x := range b.Labs {
		have[x.ID] = true
	}
	n := 0
	seen := map[string]bool{}
	for _, x := range a.Labs {
		if have[x.ID] && !seen[x.ID] {
			n++
			seen[x.ID] = true
		}
	}
	return n
}

// Count a project only once per objective even when several settings use it.
func (q *Quality) MapProjects(lib *Library, lang string, projects []Project) {
	idx := map[string]int{}
	for i, o := range q.Objectives {
		idx[o.ID] = i
		q.Objectives[i].Projects = 0
	}
	for _, p := range projects {
		seen := map[string]bool{}
		for _, row := range p.Rows {
			for _, id := range lib.Question(row[0], lang).ObjectiveIDs {
				if parent := qualityParent(lib, idx, id); parent != "" && !seen[parent] {
					seen[parent] = true
					q.Objectives[idx[parent]].Projects++
				}
			}
		}
	}
}
