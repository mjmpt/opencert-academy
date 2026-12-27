// Command editorial exports a local, read-only editorial queue.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"opencertacademy.com/oca/internal/content"
)

type Item struct {
	Priority string   `json:"priority"`
	Reason   string   `json:"reason"`
	Evidence []string `json:"evidence"`
	Kind     string   `json:"kind"`
}
type ExamQueue struct {
	Exam  string `json:"exam"`
	Name  string `json:"name"`
	Items []Item `json:"items"`
}
type Queue struct {
	Exams          []ExamQueue `json:"exams"`
	HeuristicNotes []string    `json:"heuristic_notes"`
}

// A check date in a statement such as "no date stated" is not a sunset.
var retirementDate = regexp.MustCompile(`(?i)(^|retires? (after|on) |last test date |outline replaced on |active until )([0-9]{4}-[0-9]{2}-[0-9]{2}|[a-z]+ [0-9]{1,2}, [0-9]{4})`)

func build(lib *content.Library, report, links string) Queue {
	q := Queue{HeuristicNotes: []string{"A matching title or question may be intentional. Check before merging.", "Coverage counts use distinct items and parent objectives. A lab gap is a review suggestion.", "Review translated choices against their original meaning. Structural checks cannot verify a translation."}}
	indexes := map[string]*ExamQueue{}
	for _, e := range lib.Registry.Exams {
		indexes[e.ID] = &ExamQueue{Exam: e.ID, Name: e.Name}
	}
	add := func(id, priority, kind, reason string, paths ...string) {
		if x := indexes[id]; x != nil {
			x.Items = append(x.Items, Item{priority, reason, paths, kind})
		}
	}
	// Scope findings to an exact Markdown exam heading. Do not copy vendor excerpts.
	exam := ""
	for i, line := range strings.Split(report, "\n") {
		if strings.HasPrefix(line, "## ") {
			exam = strings.TrimSpace(line[3:])
			continue
		}
		for _, level := range []string{"high", "medium", "low"} {
			if strings.HasPrefix(line, "- **"+strings.ToUpper(level)+"**") {
				add(exam, level, "freshness", "Vendor monitoring flagged this exam. Inspect the dated source report.", fmt.Sprintf("freshness report line %d", i+1))
			}
		}
	}
	for n, line := range strings.Split(links, "\n") {
		file, msg, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		_, path, ok := strings.Cut(filepath.ToSlash(file), "content/")
		parts := strings.Split(path, "/")
		if !ok || len(parts) < 4 {
			continue
		}
		warning := strings.HasPrefix(msg, "warning: ")
		if !strings.HasPrefix(strings.TrimPrefix(msg, "warning: "), "source ") {
			continue
		}
		priority, reason := "high", "Check the failed citation or missing expected phrase."
		if warning {
			priority, reason = "medium", "Verify source availability manually. Access warnings can be temporary."
		}
		add(parts[1], priority, "source", reason, "content/"+path, fmt.Sprintf("links.log line %d", n+1))
	}
	type record struct {
		exam, id, lang, path, kind, body            string
		objectives, answers, widgets, options, urls []string
	}
	records := map[string]map[string]record{}
	seen := map[string]record{}
	collect := func(r record, sources []content.Source) {
		for _, source := range sources {
			r.urls = append(r.urls, source.URL)
		}
		if len(r.urls) == 0 {
			add(r.exam, "high", "source", "Missing source", r.path)
		}
		key := r.exam + "/" + r.kind + "/" + r.id
		if records[key] == nil {
			records[key] = map[string]record{}
		}
		records[key][r.lang] = r
		wording := normalized(r.body)
		if len(wording) < 30 {
			return
		}
		signature := r.kind + "/" + r.lang + "/" + wording
		if prev, ok := seen[signature]; ok && prev.path != r.path {
			add(r.exam, "low", "heuristic", "Possible duplicate "+r.kind+". Compare both items.", prev.path, r.path)
		} else {
			seen[signature] = r
		}
	}
	for _, l := range lib.Lessons {
		if l.Status == "retired" {
			continue
		}
		collect(record{exam: l.Exam, id: l.ID, lang: l.Lang, path: l.Path, kind: "lesson", body: l.Title + " " + l.Summary, objectives: l.ObjectiveIDs, widgets: l.WidgetIDs}, l.Sources)
	}
	for _, v := range lib.Questions {
		if v.Status == "retired" {
			continue
		}
		if strings.Contains(v.Scenario, "```") || strings.Contains(v.Question, "```") {
			add(v.Exam, "high", "question-format", "Question text is plain text. Check for visible Markdown fences and folded code lines. Use a YAML literal block for code.", v.Path)
		}
		r := record{exam: v.Exam, id: v.ID, lang: v.Lang, path: v.Path, kind: "question", body: v.Scenario + " " + v.Question, objectives: v.ObjectiveIDs, answers: v.Answer}
		for _, opt := range v.Options {
			r.options = append(r.options, opt.ID)
		}
		collect(r, v.Sources)
	}
	same := func(a, b []string) bool {
		return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
	}
	languages := map[string][]string{}
	for _, e := range lib.Registry.Exams {
		quality := content.CourseQuality(lib, e.ID, "en")
		languages[e.ID] = quality.Languages
		registry := "registry/" + e.ID
		if date, err := time.Parse("2006-01-02", quality.Checked); err != nil || time.Since(date) > 90*24*time.Hour {
			add(e.ID, "medium", "freshness", "Registry verification date missing or older than 90 days.", registry)
		}
		if retirement := strings.ToLower(strings.TrimSpace(quality.Retirement)); retirementDate.MatchString(retirement) {
			add(e.ID, "high", "lifecycle", "Confirm retirement status and plan for archived access.", registry)
		}
		if lib.Paths != nil && lib.Paths.ForExam(e.ID) != nil {
			var original []content.Project
			for _, lang := range lib.CourseLangs(e.ID) {
				projects, err := lib.ProjectSet(e.ID, lang, original)
				file := "data/workshops/" + e.ID + "/" + lang + ".json"
				if err != nil {
					add(e.ID, "high", "project", "Check missing or inconsistent project data. Run oca check for details.", file)
					if lang == "en" {
						break
					}
					continue
				}
				if lang == "en" {
					original = projects
					quality.MapProjects(lib, lang, projects)
				}
				for _, p := range projects {
					key := "project/" + lang + "/" + normalized(p.Brief)
					if prev, ok := seen[key]; ok {
						add(e.ID, "low", "heuristic", "Possible duplicate project brief.", prev.path, file)
					} else {
						seen[key] = record{path: file}
					}
				}
			}
		}
		for _, o := range quality.Objectives {
			if o.Lessons == 0 || o.Questions == 0 {
				add(e.ID, "high", "coverage", fmt.Sprintf("%s has %d lessons and %d questions.", o.ID, o.Lessons, o.Questions), registry)
			}
			if o.Labs == 0 && o.Projects == 0 {
				add(e.ID, "low", "coverage", o.ID+" has no mapped lab or project. Check whether a practical exercise fits.", registry)
			}
		}
	}
	for _, editions := range records {
		en, ok := editions["en"]
		if !ok {
			for _, r := range editions {
				add(r.exam, "high", "translation", "Missing English source.", r.path)
			}
			continue
		}
		for _, lang := range languages[en.exam] {
			if lang == "en" {
				continue
			}
			r, ok := editions[lang]
			if !ok {
				add(en.exam, "high", "translation", "Missing "+lang+" "+en.kind+".", en.path)
				continue
			}
			if !same(r.objectives, en.objectives) || !same(r.answers, en.answers) || !same(r.options, en.options) || !same(r.widgets, en.widgets) {
				add(en.exam, "high", "translation", "Objective, answer, option or widget IDs differ.", en.path, r.path)
			}
			if !same(r.urls, en.urls) {
				add(en.exam, "medium", "source", "Check localized citation differences.", en.path, r.path)
			}
			if r.body == en.body && len(r.body) > 30 {
				add(en.exam, "medium", "heuristic", "Identical English wording.", en.path, r.path)
			}
		}
	}
	for _, x := range indexes {
		if len(x.Items) == 0 {
			continue
		}
		sort.Slice(x.Items, func(i, j int) bool {
			a, b := x.Items[i], x.Items[j]
			if a.Priority != b.Priority {
				return rank(a.Priority) < rank(b.Priority)
			}
			return a.Reason+strings.Join(a.Evidence, "/") < b.Reason+strings.Join(b.Evidence, "/")
		})
		q.Exams = append(q.Exams, *x)
	}
	sort.Slice(q.Exams, func(i, j int) bool {
		a, b := q.Exams[i], q.Exams[j]
		if a.Items[0].Priority != b.Items[0].Priority {
			return rank(a.Items[0].Priority) < rank(b.Items[0].Priority)
		}
		return a.Exam < b.Exam
	})
	return q
}

func normalized(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return strings.ContainsRune(" \t\n.,?!:;()", r) }), " ")
}
func rank(s string) int {
	switch s {
	case "high":
		return 0
	case "medium":
		return 1
	default:
		return 2
	}
}

var page = template.Must(template.New("page").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Editorial queue</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:0 1rem;color:#17212b}li{margin:.8rem 0}.high{color:#a20}.medium{color:#754d00}code{overflow-wrap:anywhere}details{padding:1rem;border-bottom:1px solid #ccc}summary{cursor:pointer}</style><h1>Editorial queue</h1><p>{{len .Exams}} courses need attention. Open a course for evidence.</p>{{range .HeuristicNotes}}<p>{{.}}</p>{{end}}{{range .Exams}}<details><summary><strong class="{{(index .Items 0).Priority}}">{{(index .Items 0).Priority}}</strong> · {{.Exam}} · {{.Name}} ({{len .Items}})</summary><ul>{{range .Items}}<li><strong class="{{.Priority}}">{{.Priority}}</strong> [{{.Kind}}] {{.Reason}}<br>Evidence: {{range .Evidence}}<code>{{.}}</code> {{end}}</li>{{end}}</ul></details>{{end}}</html>`))

func run() error {
	out := flag.String("out", "editorial-out", "output directory")
	reportPath := flag.String("report", "", "optional current freshness Markdown report")
	linksPath := flag.String("links", "", "optional oca check -links log")
	flag.Parse()
	root, err := filepath.Abs("..")
	if err != nil {
		return err
	}
	report := ""
	if *reportPath != "" {
		b, e := os.ReadFile(*reportPath)
		if e != nil {
			return e
		}
		report = string(b)
	}
	lib, err := content.Load(root)
	if err != nil {
		return err
	}
	var links []byte
	if *linksPath != "" {
		links, err = os.ReadFile(*linksPath)
		if err != nil {
			return err
		}
	}
	q := build(lib, report, string(links))
	if err = os.MkdirAll(*out, 0750); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(*out, "index.html"))
	if err != nil {
		return err
	}
	err = page.Execute(f, q)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	b, err := json.MarshalIndent(q, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(*out, "queue.json"), append(b, '\n'), 0600)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
