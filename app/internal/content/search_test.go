package content

import "testing"

func TestSearch(t *testing.T) {
	lib := &Library{Registry: Registry{Exams: []Exam{
		{ID: "az-900", Vendor: "Microsoft", Name: "Microsoft Azure Fundamentals", Code: "AZ-900", Aliases: []string{"Azure Fundamentals"}},
		{ID: "ccna-v2", Vendor: "Cisco", Name: "Cisco Certified Network Associate", Code: "200-301", Aliases: []string{"CCNA"}},
		{ID: "secplus-v8", Vendor: "CompTIA", Name: "CompTIA Security+", Code: "SY0-801", Aliases: []string{"Security+"}},
	}}}
	first := func(q string) string {
		hits := lib.Search(q, nil)
		if len(hits) == 0 {
			return ""
		}
		return hits[0].ID
	}
	cases := map[string]string{
		"AZ-900": "az-900", "az900": "az-900", "az 900": "az-900", "azure fundamentals": "az-900",
		"200-301": "ccna-v2", "ccna": "ccna-v2", "cisco": "ccna-v2",
		"SY0-801": "secplus-v8", "security+": "secplus-v8", "comptia": "secplus-v8",
		"": "", "zzzz": "",
	}
	for q, want := range cases {
		if got := first(q); got != want {
			t.Errorf("Search(%q) first = %q, want %q", q, got, want)
		}
	}
	lib.Registry.Exams = append(lib.Registry.Exams, Exam{ID: "ai-901", Vendor: "Microsoft", Name: "Microsoft Certified: Azure AI Fundamentals", Code: "AI-901", Aliases: []string{"AI-900"}})
	if hits := lib.Search("az-900", nil); len(hits) != 1 {
		t.Errorf("exact code should hide loose matches, got %d hits", len(hits))
	}
	if hits := lib.Search("az", func(e *Exam) bool { return e.ID != "az-900" && e.ID != "ai-901" }); len(hits) != 0 {
		t.Errorf("keep filter ignored: %v", hits)
	}
}

func TestPracticeDefaults(t *testing.T) {
	e := &Exam{QuestionCount: "maximum 90", DurationMinutes: "90"}
	if e.SimQuestions() != 50 || e.SimMinutes() != 90 {
		t.Errorf("defaults: %d questions, %d minutes", e.SimQuestions(), e.SimMinutes())
	}
	e.Practice = Practice{Questions: 90, ScaleMin: 100, ScaleMax: 900, Pass: 750}
	if lo, hi, pass, pct := e.Scale(); e.SimQuestions() != 90 || lo != 100 || hi != 900 || pass != 750 || pct {
		t.Errorf("practice block ignored: %d %d %d %v", lo, hi, pass, pct)
	}
	if _, _, pass, pct := (&Exam{}).Scale(); pass != 70 || !pct {
		t.Errorf("fallback scale: %d %v", pass, pct)
	}
}
