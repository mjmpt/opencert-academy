package main

import (
	"strings"
	"testing"

	"opencertacademy.com/oca/internal/content"
)

func TestBuildCoverageAndReportSignals(t *testing.T) {
	lib := &content.Library{Registry: content.Registry{Exams: []content.Exam{{ID: "ex-1", Name: "Example", Vendor: "vendor", Retirement: "2027-01-01", Domains: []content.Domain{{Objectives: []content.Objective{{ID: "obj-1"}, {ID: "obj-2"}}}}}}}, Lessons: []*content.Lesson{{Exam: "ex-1", ID: "l1", Lang: "en", ObjectiveIDs: []string{"obj-1"}}}, Questions: []*content.Question{}}
	q := build(lib, "## ex-1\n- **MEDIUM** source changed", "content/vendor/ex-1/en/questions/q.yaml: warning: source https://example.org answered 403")
	if len(q.Exams) != 1 {
		t.Fatalf("exam queue count=%d", len(q.Exams))
	}
	joined := ""
	for _, i := range q.Exams[0].Items {
		joined += i.Reason + "\n"
	}
	for _, want := range []string{"flagged this exam", "retirement", "obj-1", "obj-2", "availability manually"} {
		if !strings.Contains(joined, want) {
			t.Errorf("queue missing %q: %s", want, joined)
		}
	}
}

func TestHTMLTemplateEscapesContent(t *testing.T) {
	var b strings.Builder
	err := page.Execute(&b, Queue{Exams: []ExamQueue{{Exam: "<x>", Name: "A & B", Items: []Item{{Priority: "low", Reason: "<script>", Evidence: []string{"a&b"}, Kind: "structural"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"<x>", "<script>", "a&b"} {
		if strings.Contains(b.String(), bad) {
			t.Errorf("unescaped %q", bad)
		}
	}
	if !strings.Contains(b.String(), "&lt;script&gt;") {
		t.Fatal("expected escaped HTML")
	}
}

func TestRetirementDate(t *testing.T) {
	for _, text := range []string{"No retirement date stated on the current certification page checked 2026-12-13.", "usually three years after launch, estimated 2027", "not stated"} {
		if retirementDate.MatchString(text) {
			t.Errorf("wrong retirement flag %s", text)
		}
	}
	for _, text := range []string{"Active until November 30, 2027 (sunset date)", "English not stated, Korean versions retire after 2026-12-31", "2027-03-04"} {
		if !retirementDate.MatchString(text) {
			t.Errorf("missing retirement flag %s", text)
		}
	}
}
