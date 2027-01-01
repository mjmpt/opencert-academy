package content

import (
	"fmt"
	"testing"
)

func TestWorkshopContract(t *testing.T) {
	lib := &Library{Registry: Registry{Exams: []Exam{{ID: "exam", Domains: []Domain{{ID: "d1"}, {ID: "d2"}}}}}, questionsByID: map[string][]*Question{}}
	lib.index()
	build := func(lang string) []Project {
		var projects []Project
		for i, n := range []int{1, 1, 1, 2, 2, 4} {
			p := Project{Title: fmt.Sprint(i), Brief: "brief " + lang}
			for j := 0; j < n; j++ {
				id := fmt.Sprintf("%d-%d", i, j)
				p.Rows = append(p.Rows, []string{id, "field", "before", "after", "other", "hint " + lang, "why " + lang})
				d := "d1"
				if j == 3 {
					d = "d2"
				}
				lib.questionsByID[id] = append(lib.questionsByID[id], &Question{ID: id, Lang: lang, Exam: "exam", Status: "published", ObjectiveIDs: []string{d}, Sources: []Source{{URL: "https://vendor.example/doc"}}})
			}
			projects = append(projects, p)
		}
		return projects
	}
	en, fr := build("en"), build("fr")
	if err := lib.validateProjects("exam", "en", en, nil); err != nil {
		t.Fatal(err)
	}
	if err := lib.validateProjects("exam", "fr", fr, en); err != nil {
		t.Fatal(err)
	}
	q := CourseQuality(lib, "exam", "en")
	q.MapProjects(lib, "en", en)
	if q.Objectives[0].Projects != 6 || q.Objectives[1].Projects != 1 {
		t.Fatalf("duplicate project counts %v", q)
	}
	reject := func() {
		t.Helper()
		if lib.validateProjects("exam", "fr", fr, en) == nil {
			t.Fatal("bad project set accepted")
		}
	}
	row := fr[0].Rows[0]
	for i, v := range map[int]string{0: "1-0", 1: " ", 3: "BEFORE", 5: "hint en", 6: "why en"} {
		old := row[i]
		row[i] = v
		reject()
		row[i] = old
	}
	lib.Question("5-3", "fr").ObjectiveIDs = []string{"d1"}
	reject()
	lib.Question("5-3", "fr").ObjectiveIDs = []string{"d2"}
	lib.Question("0-0", "fr").SavedAttemptsOnly = true
	reject()
	lib.Question("0-0", "fr").SavedAttemptsOnly = false
	lib.Question("0-0", "fr").Sources = nil
	reject()
}

// New workshops may give every project linked decisions as long as each project
// stays within one to four settings and the whole set keeps at least eleven.
func TestWorkshopFlexibleRows(t *testing.T) {
	build := func(sizes []int) (*Library, []Project) {
		lib := &Library{Registry: Registry{Exams: []Exam{{ID: "exam", Domains: []Domain{{ID: "d1"}, {ID: "d2"}}}}}, questionsByID: map[string][]*Question{}}
		lib.index()
		var projects []Project
		for i, n := range sizes {
			p := Project{Title: fmt.Sprint(i), Brief: "brief"}
			for j := 0; j < n; j++ {
				id := fmt.Sprintf("%d-%d", i, j)
				p.Rows = append(p.Rows, []string{id, "field", "before", "after", "other", "hint", "why"})
				d := "d1"
				if j == 3 {
					d = "d2"
				}
				lib.questionsByID[id] = append(lib.questionsByID[id], &Question{ID: id, Lang: "en", Exam: "exam", Status: "published", ObjectiveIDs: []string{d}, Sources: []Source{{URL: "https://vendor.example/doc"}}})
			}
			projects = append(projects, p)
		}
		return lib, projects
	}
	lib, projects := build([]int{2, 2, 2, 2, 2, 4})
	if err := lib.validateProjects("exam", "en", projects, nil); err != nil {
		t.Fatalf("two decisions per project should pass: %v", err)
	}
	lib2, short := build([]int{2, 2, 2, 1, 2, 4})
	if err := lib2.validateProjects("exam", "en", short, nil); err == nil {
		t.Fatal("single-decision change accepted")
	}
	lib3, wide := build([]int{5, 2, 2, 2, 2, 4})
	if err := lib3.validateProjects("exam", "en", wide, nil); err == nil {
		t.Fatal("project with five decisions accepted")
	}
}
