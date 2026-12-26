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

func TestFreshnessCalendarDates(t *testing.T) {
	lib := &Library{Registry: Registry{Exams: []Exam{{ID: "test", Retirement: "2026-12-31", VersionNotes: "2026-12-31 and 2026-12-25"}}}}
	rep, err := lib.Freshness(context.Background(), http.DefaultClient, t.TempDir(), time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC))
	if err != nil || len(rep.Findings) != 1 || !strings.Contains(rep.Findings[0].What, "5 days away") {
		t.Fatalf("date findings %+v, %v", rep, err)
	}
}

func TestFreshnessPDFContent(t *testing.T) {
	body := "%PDF-1.7\x00\xff"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
	defer server.Close()
	dir := t.TempDir()
	check := func(path string) *Finding {
		f, _, err := comparePage(context.Background(), server.Client(), dir, "example", server.URL+path)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	if check("/download") != nil || check("/download") != nil {
		t.Fatal("unexpected PDF change")
	}
	body += "new"
	if f := check("/download"); f == nil || f.Level != "high" || len(f.Added) > 0 {
		t.Fatalf("expected PDF change without binary excerpts: %+v", f)
	}
	body = "HTML viewer"
	if f := check("/guide.pdf"); f == nil || f.Level != "medium" {
		t.Fatalf("viewer mistaken for a PDF: %+v", f)
	}
}

func TestFreshnessTruncatesAtCharacterBoundary(t *testing.T) {
	s := strings.Repeat("a", 299) + "日本語"
	got := sentences(s + ". " + s)
	if len(got) != 1 || got[0] != strings.Repeat("a", 299)+"..." {
		t.Fatal(got)
	}
}
