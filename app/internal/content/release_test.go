package content

import (
	"strings"
	"testing"
)

func TestReleaseReview(t *testing.T) {
	r := Review{Expert: Reviewer{By: "A", Date: "2026-01-02"}, Second: Reviewer{By: "B", Date: "2026-01-03"}}
	for _, tc := range []struct {
		name, status string
		review       Review
		body         string
		bad          bool
	}{
		{"complete", "published", r, "A forecast is a shared expectation.", false},
		{"draft", "draft", r, "", true},
		{"empty", "published", Review{}, "", true},
		{"same", "published", Review{r.Expert, Reviewer{" a ", "2026-01-03"}}, "", true},
		{"invalid date", "published", Review{r.Expert, Reviewer{"B", "yesterday"}}, "", true},
		{"order", "published", Review{r.Second, r.Expert}, "", true},
		{"prediction", "published", r, "The exam tests hardest here.", true},
		{"prediction ja", "published", r, "この問題は試験に出ます。", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lib := Library{Questions: []*Question{{Exam: "new", Lang: "ja", Status: tc.status, Review: tc.review, Question: tc.body}}}
			if p := lib.CheckRelease(); (len(p) > 0) != tc.bad {
				t.Fatalf("unexpected problems %v", p)
			}
		})
	}
}

func TestReleaseDoesNotInheritApproval(t *testing.T) {
	en := &Lesson{Exam: "new", Lang: "en", ID: "one", Status: "published", Review: Review{Expert: Reviewer{By: "A"}}}
	ja := &Lesson{Exam: "new", Lang: "ja", ID: "one"}
	lib := Library{Lessons: []*Lesson{en, ja}}
	lib.inheritTranslations()
	if ja.Status != "draft" || ja.Review != (Review{}) {
		t.Fatal("translation inherited approval")
	}
	if !requiresReview("focp", "en") || !requiresReview("focp", "ja") || !requiresReview("az-104", "new") {
		t.Fatal("review gate missing")
	}
}

func TestReleaseOverlap(t *testing.T) {
	text := "a b c d e f g h i j k l m n o p q r s t u v w x y z"
	index := sourcePassages(text)
	if copiedPassage(index, "intro, "+strings.ToUpper(text)+"!") == "" || copiedPassage(index, text[2:]) != "" {
		t.Fatal("unexpected overlap threshold")
	}
}

func TestReleaseBranchPositions(t *testing.T) {
	lab := LabRef{ID: "test", branch: map[string]branchNodeSpec{}}
	for _, key := range strings.Fields("a b c d e f") {
		lab.branch[key] = branchNodeSpec{Choices: []branchChoiceSpec{{Verdict: "best"}, {Verdict: "avoid"}}}
	}
	l := &Lesson{Exam: "new", Lang: "en", Status: "published", Review: Review{Reviewer{"A", "2026-01-01"}, Reviewer{"B", "2026-01-01"}}, Labs: []LabRef{lab}}
	lib := Library{Lessons: []*Lesson{l}}
	if p := lib.CheckRelease(); len(p) != 1 || !strings.Contains(p[0].Msg, "position counts") {
		t.Fatal(p)
	}
	for _, key := range []string{"a", "b", "c"} {
		c := lab.branch[key].Choices
		c[0], c[1] = c[1], c[0]
	}
	if p := lib.CheckRelease(); len(p) > 0 {
		t.Fatal(p)
	}
	lab.branch["a"].Choices[0].Verdict = "best"
	if p := lib.CheckRelease(); len(p) == 0 {
		t.Fatal("accepted multiple best choices")
	}
}

func TestReleaseUnknownPractice(t *testing.T) {
	e := &Exam{ID: "new", QuestionCount: "50", DurationMinutes: "60", PassingScore: "to confirm"}
	lib := Library{exams: map[string]*Exam{"new": e}, introList: []*Intro{{Exam: "new", Lang: "en", Status: "published", Review: Review{Reviewer{"A", "2026-01-01"}, Reviewer{"B", "2026-01-01"}}}}}
	if p := lib.CheckRelease(); len(p) != 1 || !strings.Contains(p[0].Msg, "practice.estimated") {
		t.Fatal(p)
	}
	e.Practice.Estimated = []string{"pass"}
	if p := lib.CheckRelease(); len(p) > 0 {
		t.Fatal(p)
	}
}
