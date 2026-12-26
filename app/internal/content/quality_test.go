package content

import (
	"reflect"
	"testing"
)

func TestCourseQualityCoverageParityAndEvidence(t *testing.T) {
	lib := &Library{
		Registry: Registry{Exams: []Exam{{ID: "x", Checked: "2026-01-02", Version: "v2", Retirement: "2027-01-01", Sources: []string{"https://vendor/exam"}, Domains: []Domain{{ID: "d1", Name: "Domain", Objectives: []Objective{{ID: "o1", Name: "Objective"}}}, {ID: "d2", Name: "Empty domain"}}}}},
		Lessons: []*Lesson{
			{Exam: "x", ID: "l1", Lang: "en", Status: "published", ObjectiveIDs: []string{"o1"}, Labs: []LabRef{{ID: "lab"}}, Sources: []Source{{URL: "https://vendor/lesson"}}, Review: Review{Expert: Reviewer{By: "Reviewer", Date: "2026-02-03"}}},
			{Exam: "x", ID: "l1", Lang: "fr", Status: "published", ObjectiveIDs: []string{"o1"}, Labs: []LabRef{{ID: "lab"}}},
			{Exam: "x", ID: "l2", Lang: "en", Status: "draft", ObjectiveIDs: []string{"d2"}},
		},
		Questions: []*Question{
			{Exam: "x", ID: "q1", Lang: "en", Status: "published", ObjectiveIDs: []string{"o1"}},
			{Exam: "x", ID: "q1", Lang: "fr", Status: "published", ObjectiveIDs: []string{"o1"}},
		},
	}
	got := CourseQuality(lib, "x", "fr")
	if got.Checked != "2026-01-02" || got.Version != "v2" || got.Retirement != "2027-01-01" {
		t.Fatalf("metadata = %+v", got)
	}
	if got.Lessons != 1 || got.Questions != 1 || got.Reviewed != 0 || got.LastReview != "" {
		t.Fatalf("counts/evidence = %+v", got)
	}
	if got.Parity != (QualityParity{Lessons: 1, Questions: 1, Labs: 1}) {
		t.Fatalf("parity = %+v", got.Parity)
	}
	if len(got.Objectives) != 2 || got.Objectives[0].Lessons != 1 || got.Objectives[0].Questions != 1 || got.Objectives[0].Labs != 1 || got.Objectives[1].ID != "d2" {
		t.Fatalf("objectives = %+v", got.Objectives)
	}
	if !reflect.DeepEqual(got.Sources, []string{"https://vendor/exam"}) || !reflect.DeepEqual(got.Languages, []string{"en", "fr"}) {
		t.Fatalf("sources/languages = %v / %v", got.Sources, got.Languages)
	}
}

func TestCourseQualityUsesNativeItemsAndCountsReviewEvidence(t *testing.T) {
	lib := &Library{
		Registry: Registry{Exams: []Exam{{ID: "x", Domains: []Domain{{ID: "d"}}}}},
		Lessons: []*Lesson{
			{Exam: "x", ID: "native", Lang: "en", Status: "published", ObjectiveIDs: []string{"d"}},
			{Exam: "x", ID: "native", Lang: "fr", Status: "published", ObjectiveIDs: []string{"d"}, Review: Review{Second: Reviewer{By: "Reviewer", Date: "2026-03-04"}}},
			{Exam: "x", ID: "fallback", Lang: "en", Status: "published", ObjectiveIDs: []string{"d"}},
			{Exam: "x", ID: "retired", Lang: "fr", Status: "retired", ObjectiveIDs: []string{"d"}},
		},
	}
	got := CourseQuality(lib, "x", "fr")
	if got.Lessons != 1 || got.Reviewed != 1 || got.LastReview != "2026-03-04" {
		t.Fatalf("result = %+v", got)
	}
	if got.Parity.Lessons != 1 {
		t.Fatalf("parity = %+v", got.Parity)
	}
}

func TestCourseQualityUnknownExamIsEmpty(t *testing.T) {
	if got := CourseQuality(&Library{}, "missing", "en"); got.Lessons != 0 || got.Objectives == nil {
		t.Fatalf("result = %+v", got)
	}
}
