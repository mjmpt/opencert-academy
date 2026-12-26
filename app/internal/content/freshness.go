package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Freshness support: `oca freshness` saves the text of every registry source
// page and compares it with the previous run, so changes on vendor pages
// (new objectives, renamed products, retirements, new scoring) show up as a
// short list instead of a full re-read. See docs/freshness-agent.md.

// Finding is one change worth a look.
type Finding struct {
	Exam    string
	Level   string // "high", "medium", "low"
	URL     string
	What    string
	Added   []string
	Removed []string
}

// FreshnessReport is the result of one run.
type FreshnessReport struct {
	Date     time.Time
	Pages    int
	Baseline int // pages seen for the first time (snapshot saved, nothing to compare)
	Findings []Finding
}

// keywords that make a changed sentence a high-priority finding.
var freshKeywords = regexp.MustCompile(`(?i)retire|new version|objective|skills measured|exam guide|passing|scaled score|number of questions|minutes|duration|language|launch|beta|price|renamed|formerly|now called`)

var reSentence = regexp.MustCompile(`[.!?;]\s+`)
var reDate = regexp.MustCompile(`\b(20\d\d)-(\d\d)-(\d\d)\b`)

// sentences splits normalized page text into unique sentences of useful size.
func sentences(text string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range reSentence.Split(text, -1) {
		s = strings.TrimSpace(s)
		if len(s) < 25 {
			continue
		}
		if len(s) > 300 {
			end := 300
			for !utf8.RuneStart(s[end]) {
				end--
			}
			s = s[:end] + "..."
		}
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func diffSets(old, cur []string) (added, removed []string) {
	o, c := map[string]bool{}, map[string]bool{}
	for _, s := range old {
		o[s] = true
	}
	for _, s := range cur {
		c[s] = true
		if !o[s] {
			added = append(added, s)
		}
	}
	for _, s := range old {
		if !c[s] {
			removed = append(removed, s)
		}
	}
	return added, removed
}

// Freshness fetches each registry source page, compares it with the snapshot
// in snapDir and saves the new snapshot. It also lists retirement dates within
// 90 days and the practice values that are still estimates. Pages that answer
// with an error keep their old snapshot.
func (lib *Library) Freshness(ctx context.Context, client *http.Client, snapDir string, now time.Time) (*FreshnessReport, error) {
	rep := &FreshnessReport{Date: now}
	type job struct{ exam, url string }
	var jobs []job
	for _, e := range lib.Registry.Exams {
		for _, u := range e.Sources {
			jobs = append(jobs, job{e.ID, u})
		}
	}
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, 4)
		err error
	)
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			f, base, e := comparePage(ctx, client, snapDir, j.exam, j.url)
			mu.Lock()
			defer mu.Unlock()
			rep.Pages++
			if base {
				rep.Baseline++
			}
			if e != nil && err == nil {
				err = e
			}
			if f != nil {
				rep.Findings = append(rep.Findings, *f)
			}
		}(j)
	}
	wg.Wait()
	if err != nil {
		return nil, err
	}
	today := now.UTC().Truncate(24 * time.Hour)
	for _, e := range lib.Registry.Exams {
		seenDates := map[string]bool{}
		for _, m := range reDate.FindAllString(string(e.Retirement)+" "+e.VersionNotes, -1) {
			d, perr := time.Parse("2006-01-02", m)
			if perr != nil || seenDates[m] {
				continue
			}
			seenDates[m] = true
			if days := int(d.Sub(today) / (24 * time.Hour)); days >= 0 && days <= 90 {
				rep.Findings = append(rep.Findings, Finding{Exam: e.ID, Level: "high", What: fmt.Sprintf("Date %s in the registry retirement or version notes is %d days away: check the vendor page and plan the update.", m, days)})
			}
		}
		if len(e.Practice.Estimated) > 0 {
			rep.Findings = append(rep.Findings, Finding{Exam: e.ID, Level: "low", What: "Practice values still estimated (" + strings.Join(e.Practice.Estimated, ", ") + "): check whether the vendor now publishes them."})
		}
		if t, perr := time.Parse("2006-01-02", string(e.Checked)); perr == nil && now.Sub(t) > 60*24*time.Hour {
			rep.Findings = append(rep.Findings, Finding{Exam: e.ID, Level: "medium", What: fmt.Sprintf("Registry facts last checked %s, more than 60 days ago.", e.Checked)})
		}
	}
	rank := map[string]int{"high": 0, "medium": 1, "low": 2}
	sort.SliceStable(rep.Findings, func(i, j int) bool {
		a, b := rep.Findings[i], rep.Findings[j]
		if a.Exam != b.Exam {
			return a.Exam < b.Exam
		}
		return rank[a.Level] < rank[b.Level]
	})
	return rep, nil
}

// comparePage returns a finding when the page changed or failed, and whether
// this was the first snapshot of the page.
func comparePage(ctx context.Context, client *http.Client, snapDir, exam, u string) (*Finding, bool, error) {
	sum := sha256.Sum256([]byte(u))
	dir := filepath.Join(snapDir, exam)
	path := filepath.Join(dir, hex.EncodeToString(sum[:6])+".txt")
	// The GitHub viewer changes independently of the curriculum it displays.
	target := u
	const viewer = "https://github.com/cncf/curriculum/blob/main/"
	if strings.HasPrefix(u, viewer) && strings.HasSuffix(u, ".pdf") {
		target = "https://raw.githubusercontent.com/cncf/curriculum/main/" + strings.TrimPrefix(u, viewer)
	}
	status, body, _, ferr := fetchRaw(ctx, client, target)
	if ferr != nil || status != http.StatusOK {
		msg := fmt.Sprintf("answered %d", status)
		if ferr != nil {
			msg = ferr.Error()
		}
		return &Finding{Exam: exam, Level: "medium", URL: u, What: "Page could not be read: " + msg + ". Check it by hand (some vendor sites refuse automated requests)."}, false, nil
	}
	var cur []string
	pdf := strings.HasPrefix(body, "%PDF-")
	if !pdf && strings.HasSuffix(strings.ToLower(target), ".pdf") {
		return &Finding{Exam: exam, Level: "medium", URL: u, What: "Expected a PDF but received another format. Check the download link."}, false, nil
	}
	var text string
	if pdf {
		h := sha256.Sum256([]byte(body))
		cur = []string{"sha256 " + hex.EncodeToString(h[:])}
	} else {
		text = normalize(reTag.ReplaceAllString(reScript.ReplaceAllString(body, " "), " "))
		cur = sentences(text)
	}
	raw, rerr := os.ReadFile(path) // #nosec G304 -- path built from a hash inside the snapshot folder
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, false, err
	}
	if err := os.WriteFile(path, []byte(u+"\n"+strings.Join(cur, "\n")+"\n"), 0o600); err != nil {
		return nil, false, err
	}
	if rerr != nil {
		if !pdf && len(text) < 400 {
			return &Finding{Exam: exam, Level: "low", URL: u, What: "Page text is very short (the page is probably built by JavaScript); changes cannot be detected automatically. Check it by hand."}, true, nil
		}
		return nil, true, nil
	}
	// Older releases sometimes wrote binary documents as text snapshots.
	if !utf8.Valid(raw) || strings.ContainsRune(string(raw), 0) {
		return &Finding{Exam: exam, Level: "medium", URL: u, What: "The previous snapshot contains invalid text. Check the source against the registry."}, false, nil
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(lines) > 0 {
		lines = lines[1:] // URL line
	}
	added, removed := diffSets(lines, cur)
	if len(added) == 0 && len(removed) == 0 {
		return nil, false, nil
	}
	f := &Finding{Exam: exam, Level: "medium", URL: u}
	if pdf {
		f.Level, f.What = "high", "The PDF changed. Read the new version and compare it with the registry."
		return f, false, nil
	}
	for _, s := range append(append([]string{}, added...), removed...) {
		if freshKeywords.MatchString(s) {
			f.Level = "high"
			break
		}
	}
	f.What = fmt.Sprintf("%d sentence(s) added, %d removed.", len(added), len(removed))
	const maxShown = 12
	f.Added, f.Removed = clip(added, maxShown), clip(removed, maxShown)
	return f, false, nil
}

func clip(s []string, n int) []string {
	if len(s) > n {
		return append(s[:n:n], fmt.Sprintf("(and %d more)", len(s)-n))
	}
	return s
}

// Markdown renders the report.
func (r *FreshnessReport) Markdown(linkProblems []Problem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Freshness report %s\n\n", r.Date.Format("2006-01-02"))
	fmt.Fprintf(&b, "Pages checked: %d. First snapshots (nothing to compare yet): %d. Findings: %d. Source link problems: %d.\n\n", r.Pages, r.Baseline, len(r.Findings), len(linkProblems))
	b.WriteString("Generated by `oca freshness`. Vendor text below is quoted only to show what changed; do not copy it into lessons.\n\n")
	count := map[string]int{}
	for _, f := range r.Findings {
		count[f.Level]++
	}
	fmt.Fprintf(&b, "Summary: %d high, %d medium, %d low.\n", count["high"], count["medium"], count["low"])
	cur := ""
	for _, f := range r.Findings {
		if f.Exam != cur {
			cur = f.Exam
			fmt.Fprintf(&b, "\n## %s\n", cur)
		}
		fmt.Fprintf(&b, "\n- **%s**", strings.ToUpper(f.Level))
		if f.URL != "" {
			fmt.Fprintf(&b, " %s", f.URL)
		}
		fmt.Fprintf(&b, ": %s\n", f.What)
		for _, s := range f.Added {
			fmt.Fprintf(&b, "  - added: %s\n", s)
		}
		for _, s := range f.Removed {
			fmt.Fprintf(&b, "  - removed: %s\n", s)
		}
	}
	if len(linkProblems) > 0 {
		b.WriteString("\n## Lesson and question sources (`oca check -links`)\n\n")
		for _, p := range linkProblems {
			fmt.Fprintf(&b, "- %s\n", p)
		}
	}
	return b.String()
}
