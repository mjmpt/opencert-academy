package content

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFreshness(t *testing.T) {
	page := "<html><body><p>This exam measures cloud concepts and core services for new administrators.</p><p>The exam has 50 questions and lasts 45 minutes in total.</p>" + strings.Repeat("<p>Candidates should read the official documentation and practice in a lab before they book.</p>", 5) + "</body></html>"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(page))
	}))
	defer ts.Close()
	now := time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)
	lib := &Library{Registry: Registry{Exams: []Exam{{
		ID: "x-100", Sources: []string{ts.URL + "/exam"},
		Retirement: "2027-01-15", Checked: "2026-08-01",
		Practice: Practice{Estimated: []string{"pass"}},
	}}}}
	dir := t.TempDir()
	ctx := context.Background()

	rep, err := lib.Freshness(ctx, ts.Client(), dir, now)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Pages != 1 || rep.Baseline != 1 {
		t.Fatalf("first run: pages %d, baseline %d", rep.Pages, rep.Baseline)
	}
	levels := map[string]bool{}
	for _, f := range rep.Findings {
		if f.URL != "" {
			t.Errorf("first run reported a page change: %+v", f)
		}
		levels[f.Level] = true
	}
	if !levels["high"] || !levels["medium"] || !levels["low"] {
		t.Errorf("want retirement (high), stale check (medium) and estimate (low) findings, got %+v", rep.Findings)
	}

	// Same page: no page finding. Changed page: a high finding with the new sentence.
	rep, _ = lib.Freshness(ctx, ts.Client(), dir, now)
	for _, f := range rep.Findings {
		if f.URL != "" {
			t.Errorf("unchanged page reported: %+v", f)
		}
	}
	page = strings.Replace(page, "50 questions and lasts 45 minutes", "60 questions and lasts 60 minutes", 1)
	rep, _ = lib.Freshness(ctx, ts.Client(), dir, now)
	var got *Finding
	for i := range rep.Findings {
		if rep.Findings[i].URL != "" {
			got = &rep.Findings[i]
		}
	}
	if got == nil || got.Level != "high" || len(got.Added) != 1 || len(got.Removed) != 1 || !strings.Contains(got.Added[0], "60 questions") {
		t.Fatalf("changed page: %+v", got)
	}
	if md := rep.Markdown(nil); !strings.Contains(md, "added: the exam has 60 questions") {
		t.Errorf("report lacks the change:\n%s", md)
	}
}
