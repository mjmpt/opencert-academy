package content

import "testing"

func TestSavedQuestionsStayOutOfPractice(t *testing.T) {
	live := &Question{ID: "current", Exam: "x", Lang: "en", Status: "published", ObjectiveIDs: []string{"d"}}
	prior := &Question{ID: "prior", Exam: "x", Lang: "en", Status: "published", SavedAttemptsOnly: true, Withdrawn: true, ObjectiveIDs: []string{"d"}}
	translated := &Question{ID: "prior", Exam: "x", Lang: "es", Status: "published"}
	base := []*Question{live, prior}
	lib := &Library{Registry: Registry{Exams: []Exam{{ID: "x", Domains: []Domain{{ID: "d"}}}}}, Questions: []*Question{live, prior, translated}, englishByExam: map[string][]*Question{"x": base}}
	lib.index()
	lib.inheritTranslations()
	if !translated.SavedAttemptsOnly || !translated.Withdrawn {
		t.Fatal("translation lost replay restriction or withdrawal state")
	}
	for _, l := range []string{"en", "es"} {
		want := map[string]int{"en": 1, "es": 0}[l]
		if report := CourseQuality(lib, "x", l); report.Questions != want {
			t.Fatalf("%s coverage includes historical questions: %d", l, report.Questions)
		}
	}
	for _, status := range []string{"published", "draft", "in-review", "retired", "needs-recheck"} {
		prior.Status = status
		for _, allowDrafts := range []bool{false, true} {
			if got := lib.QuestionsForObjective("x", "d", allowDrafts); len(got) != 1 || got[0] != live {
				t.Fatalf("%s question leaked into practice", status)
			}
		}
		got := lib.SavedQuestions("x")
		if status == "published" {
			if len(got) != 1 || got[0] != prior {
				t.Fatal("missing replay question")
			}
		} else if len(got) != 0 {
			t.Fatalf("%s question leaked into replay", status)
		}
	}
}
