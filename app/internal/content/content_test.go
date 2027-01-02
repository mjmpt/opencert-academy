package content

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Tests share only the read-only repository fixture. Temporary trees still load independently.
var repositoryLibrary = sync.OnceValues(func() (*Library, error) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		return nil, err
	}
	return Load(root)
})

// The real content in the repository must pass every rule.
func TestRepositoryContentIsClean(t *testing.T) {
	lib, err := repositoryLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.Registry.Exams) < 7 {
		t.Errorf("registry has %d exams, want at least 7", len(lib.Registry.Exams))
	}
	for _, p := range append(lib.Check(), lib.CheckCoverage()...) {
		t.Errorf("%s", p)
	}
}

func TestRegistryIndex(t *testing.T) {
	lib, err := repositoryLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if got := lib.DomainOf("az900-2.3.3"); got != "az900-2" {
		t.Errorf("DomainOf(az900-2.3.3) = %q", got)
	}
	if got := lib.DomainOf("clf-4.1"); got != "clf-4" {
		t.Errorf("DomainOf(clf-4.1) = %q", got)
	}
	if lib.ObjectiveName("az900-3.2.3") != "Describe the purpose of resource locks" {
		t.Errorf("unexpected objective name %q", lib.ObjectiveName("az900-3.2.3"))
	}
}

func TestWeightValue(t *testing.T) {
	cases := map[string]float64{"25-30%": 27.5, "~18%": 18, "24%": 24, "not stated": 0, "": 0}
	for in, want := range cases {
		if got := (Domain{Weight: Text(in)}).WeightValue(); got != want {
			t.Errorf("WeightValue(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestTextInt(t *testing.T) {
	cases := map[string]int{"65 (50 scored, 15 unscored)": 65, "90": 90, "not stated": 0, "maximum 90": 0}
	for in, want := range cases {
		if got := Text(in).Int(); got != want {
			t.Errorf("Int(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestNaturalLess(t *testing.T) {
	if !naturalLess("az900-l-1.9", "az900-l-1.10") || naturalLess("az900-l-2.1", "az900-l-1.10") {
		t.Error("natural sort is wrong")
	}
}

// writeLib builds a tiny project with one exam and the given content files.
func writeLib(t *testing.T, files map[string]string) *Library {
	t.Helper()
	dir := t.TempDir()
	reg := `exams:
  - id: ex-1
    vendor: V
    name: Example
    version: "v1"
    domains:
      - id: ex1-1
        name: One
        weight: "60%"
        objectives:
          - { id: ex1-1.1, name: First }
      - id: ex1-2
        name: Two
        weight: "40%"
        objectives:
          - { id: ex1-2.1, name: Second }
`
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, "data"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "data", "exam-registry.yaml"), []byte(reg), 0o644))
	for name, body := range files {
		p := filepath.Join(dir, "content", filepath.FromSlash(name))
		must(os.MkdirAll(filepath.Dir(p), 0o755))
		must(os.WriteFile(p, []byte(body), 0o644))
	}
	lib, err := Load(dir)
	must(err)
	return lib
}

const goodQ = `id: ex-q-1
exam: ex-1
exam_version: "v1"
objective_ids: [ex1-1.1]
type: single
origin: human
lang: en
question: What?
options:
  - { id: a, text: "A" }
  - { id: b, text: "B" }
  - { id: c, text: "C" }
answer: [a]
explanation:
  correct: Because.
  wrong: { b: No., c: No. }
sources:
  - { url: "https://learn.microsoft.com/x", title: "T", checked: 2026-11-21 }
status: draft
`

func TestCheckAcceptsGoodItem(t *testing.T) {
	lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": goodQ})
	if p := lib.Check(); len(p) != 0 {
		t.Fatalf("unexpected problems: %v", p)
	}
}

func TestCheckAcceptsWithdrawnSavedQuestionWithoutAnswer(t *testing.T) {
	body := strings.Replace(goodQ, "answer: [a]", "answer: []\nwithdrawn: true\nsaved_attempts_only: true", 1)
	body = strings.Replace(body, "correct: Because.", "correct: Withdrawn. The old scenario has no valid answer.", 1)
	body = strings.Replace(body, "{ b: No., c: No. }", "{ a: No., b: No., c: No. }", 1)
	lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": body})
	if problems := lib.Check(); len(problems) != 0 {
		t.Fatalf("withdrawn saved item rejected: %v", problems)
	}
}

func TestCheckRejectsWithdrawnQuestionWithoutSavedOnly(t *testing.T) {
	body := strings.Replace(goodQ, "answer: [a]", "answer: []\nwithdrawn: true", 1)
	lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": body})
	if problems := lib.Check(); !hasProblem(problems, "withdrawn question must be saved-attempts-only") {
		t.Fatalf("want withdrawn restriction error, got %v", problems)
	}
}

func TestCheckRejectsAnsweredWithdrawnQuestion(t *testing.T) {
	body := strings.Replace(goodQ, "answer: [a]", "answer: [a]\nwithdrawn: true\nsaved_attempts_only: true", 1)
	lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": body})
	if problems := lib.Check(); !hasProblem(problems, "withdrawn question must not have an answer") {
		t.Fatalf("want withdrawn answer error, got %v", problems)
	}
}

func hasProblem(problems []Problem, text string) bool {
	for _, problem := range problems {
		if strings.Contains(problem.Msg, text) {
			return true
		}
	}
	return false
}

func TestCheckSourceURLVendorDomains(t *testing.T) {
	allowed := []string{
		"https://scrum.org/",
		"https://www.scrumguides.org/scrum-guide.html",
		"https://next.nutanix.com/how-it-works-22/running-nutanix-cluster-check-log-collector-using-prism-web-console-37399",
		"https://istqb.org/",
		"https://sjsi.org/",
		"https://www.isaca.org/resources",
		"https://docs.github.com/en",
		"https://github.com/cncf/curriculum/blob/main/cks/README.md",
		"https://github.com/GoogleContainerTools/distroless",
		"https://postgres-operator.readthedocs.io/en/latest/reference/cluster_manifest/",
		"https://cli.github.com/manual/gh_secret_set",
		"https://prometheus.io/docs/",
		"https://kyverno.io/docs/",
		"https://docs.cilium.io/",
		"https://opengitops.dev/",
		"https://bind9.readthedocs.io/en/v9.20.19/manpages.html",
		"https://software.es.net/iperf/invoking.html",
	}
	for _, raw := range allowed {
		t.Run(raw, func(t *testing.T) {
			if msg := checkSourceURL(raw); msg != "" {
				t.Errorf("checkSourceURL(%q) = %q, want accepted", raw, msg)
			}
		})
	}

	rejected := []string{
		"https://next.nutanix.com/how-it-works-22/other-post",
		"https://scrum.org.example.com/",
		"https://scrumguides.org.evil.test/",
		"https://istqb.org.attacker.test/",
		"https://sjsi.org.attacker.test/",
		"https://isaca.org.attacker.test/",
		"https://docs.github.com.attacker.test/",
		"https://bind9.readthedocs.io.attacker.test/",
		"https://software.es.net.attacker.test/",
		"https://github.com/user/repo",
		"https://github.com/GoogleContainerTools/distroless/issues/1",
		"https://github.com/cncf/curriculum/blob/main/cks/README.md/../../other",
		"https://user.github.io/course/",
	}
	for _, raw := range rejected {
		t.Run(raw, func(t *testing.T) {
			if msg := checkSourceURL(raw); msg != "domain is not on the allowed vendor list" {
				t.Errorf("checkSourceURL(%q) = %q, want domain rejection", raw, msg)
			}
		})
	}
}

func TestCheckRejectsBadItems(t *testing.T) {
	cases := map[string]struct{ from, to, want string }{
		"unknown objective":         {"[ex1-1.1]", "[ex1-9.9]", "not in the registry"},
		"no objective":              {"[ex1-1.1]", "[]", "at least one objective"},
		"duplicate source":          {"sources:\n", "sources:\n  - { url: https://learn.microsoft.com/x, title: T, checked: 2026-11-21 }\n", "duplicate source URL"},
		"bad domain":                {"learn.microsoft.com/x", "example.com/x", "allowed vendor list"},
		"http source":               {"https://learn", "http://learn", "https"},
		"answer not option":         {"answer: [a]", "answer: [z]", "not an option"},
		"two answers":               {"answer: [a]", "answer: [a, b]", "has 2 answers"},
		"duplicate answer":          {"answer: [a]", "answer: [a, a]", "duplicate answer"},
		"duplicate option text":     {`text: "B"`, `text: " A "`, "duplicate option text"},
		"contradictory explanation": {"{ b: No., c: No. }", "{ a: No., b: No., c: No. }", "also has a wrong explanation"},
		"unknown explanation":       {"{ b: No., c: No. }", "{ z: No., b: No., c: No. }", "wrong explanation for unknown option"},
		"blank explanation":         {"correct: Because.", "correct: '  '", "missing explanation"},
		"wrong ID only":             {"{ b: No., c: No. }", "{ b: c, c: No. }", "only an option ID"},
		"correct ID only":           {"correct: Because.", "correct: a", "only an option ID"},
		"missing wrong":             {"{ b: No., c: No. }", "{ b: No. }", `"c" has no explanation`},
		"version mismatch":          {`exam_version: "v1"`, `exam_version: "v0"`, "does not match"},
		"bad status":                {"status: draft", "status: live", "not valid"},
		"published alone":           {"status: draft", "status: published", "expert and a second"},
		"answer as stem":            {"question: What?", "question: A", "question text duplicates option"},
		"repeated scenario":         {"question: What?", "scenario: What?\nquestion: What?", "scenario duplicates"},
		"punctuation only":          {"question: What?", "scenario: What.\nquestion: What?", "scenario duplicates"},
		"placeholder stem":          {"question: What?", "question: placeholder?", "placeholder stub"},
		"placeholder expl":          {"correct: Because.", "correct: placeholder correct", "placeholder stub"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			body := strings.Replace(goodQ, c.from, c.to, 1)
			lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": body})
			probs := lib.Check()
			found := false
			for _, p := range probs {
				if strings.Contains(p.Msg, c.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("want a problem containing %q, got %v", c.want, probs)
			}
		})
	}
}

func TestCheckRejectsListLiteralSummary(t *testing.T) {
	body := strings.Replace(goodLessonEN, "title: Example Lesson", "title: Example Lesson\nsummary: \"['One.', 'Two.']\"", 1)
	lib := writeLib(t, map[string]string{"v/ex/en/lessons/l1.md": body})
	found := false
	for _, p := range lib.Check() {
		if strings.Contains(p.Msg, "list literal") {
			found = true
		}
	}
	if !found {
		t.Fatalf("want a list-literal summary problem, got %v", lib.Check())
	}
}

func TestCheckTranslationMustMatchAnswer(t *testing.T) {
	pt := strings.Replace(strings.Replace(goodQ, "lang: en", "lang: pt-br", 1), "answer: [a]", "answer: [b]", 1)
	pt = strings.Replace(pt, "{ b: No., c: No. }", "{ a: No., c: No. }", 1)
	lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": goodQ, "v/ex/pt-br/q1.yaml": pt})
	probs := lib.Check()
	if len(probs) != 1 || !strings.Contains(probs[0].Msg, "differ") {
		t.Fatalf("want one translation mismatch problem, got %v", probs)
	}
}

// A translation file may carry only the translated text; the facts that do
// not change with the language come from the English item.
func TestTranslationInheritsFromEnglish(t *testing.T) {
	pt := `id: ex-q-1
exam: ex-1
lang: pt-br
question: O quê?
options:
  - { id: a, text: "A" }
  - { id: b, text: "B" }
  - { id: c, text: "C" }
explanation:
  correct: Porque.
  wrong: { b: Não., c: Não. }
`
	lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": goodQ, "v/ex/pt-br/q1.yaml": pt})
	if p := lib.Check(); len(p) != 0 {
		t.Fatalf("unexpected problems: %v", p)
	}
	q := lib.Question("ex-q-1", "pt-br")
	if q.Lang != "pt-br" || q.Question != "O quê?" || len(q.Answer) != 1 || q.Answer[0] != "a" || q.Status != "draft" || len(q.Sources) != 1 {
		t.Fatalf("translation did not inherit from English: %+v", q)
	}
}

func TestUnknownFieldRejected(t *testing.T) {
	if _, err := loadQuestion([]byte(goodQ + "answr: [b]\n")); err == nil {
		t.Fatal("a misspelled field should fail to load")
	}
}

func TestLessonHTMLEscapesRawHTML(t *testing.T) {
	lesson := "---\nid: ex-l-1\nexam: ex-1\nexam_version: \"v1\"\nobjective_ids: [ex1-1.1]\nlang: en\ntitle: T\norigin: human\nsources:\n  - { url: \"https://learn.microsoft.com/x\", title: \"T\", checked: 2026-11-21 }\nstatus: draft\n---\n\n## Hi\n\n<script>alert(1)</script>\n\n[click](javascript:alert(1))\n"
	lib := writeLib(t, map[string]string{"v/ex/en/l1.md": lesson})
	if len(lib.Lessons) != 1 {
		t.Fatal("lesson not loaded")
	}
	if h := string(lib.Lessons[0].HTML); strings.Contains(h, "<script>") || strings.Contains(h, "javascript:") {
		t.Fatalf("raw HTML or script links in a lesson must not pass through: %s", h)
	}
	if p := lib.Check(); len(p) != 0 {
		t.Fatalf("unexpected problems: %v", p)
	}
}

func TestQuestionPoolExcludesRecheck(t *testing.T) {
	q2 := strings.Replace(strings.Replace(goodQ, "ex-q-1", "ex-q-2", 1), "status: draft", "status: needs-recheck", 1)
	lib := writeLib(t, map[string]string{"v/ex/en/q1.yaml": goodQ, "v/ex/en/q2.yaml": q2})
	if n := len(lib.QuestionPool("ex-1", true)); n != 1 {
		t.Errorf("pool with drafts = %d, want 1", n)
	}
	if n := len(lib.QuestionPool("ex-1", false)); n != 0 {
		t.Errorf("pool without drafts = %d, want 0", n)
	}
}

func TestWithdrawnNeverScores(t *testing.T) {
	q := Question{Withdrawn: true, SavedAttemptsOnly: true}
	if q.IsCorrect(nil) || q.IsCorrect([]string{"a"}) {
		t.Fatal("withdrawn item earned credit")
	}
}

func TestIsCorrect(t *testing.T) {
	q := &Question{Answer: []string{"a", "c"}}
	if !q.IsCorrect([]string{"c", "a"}) || q.IsCorrect([]string{"a"}) || q.IsCorrect([]string{"a", "b"}) || q.IsCorrect([]string{"a", "a"}) {
		t.Error("IsCorrect is wrong")
	}
}

func TestMatchFill(t *testing.T) {
	q := &Question{Type: "fill", Answer: []string{"b"}, Accept: []string{"list.append"},
		Options: []Option{{ID: "a", Text: "extend"}, {ID: "b", Text: "append"}, {ID: "c", Text: "insert"}}}
	cases := map[string]string{"append": "b", "  append ": "b", "Append": "", "list.append": "b", "extend": "a", "": "", "pop": ""}
	for in, want := range cases {
		if got := q.MatchFill(in); got != want {
			t.Errorf("MatchFill(%q) = %q, want %q", in, got, want)
		}
	}
	q.FoldCase = true
	if q.MatchFill("APPEND") != "b" || q.MatchFill("List.Append") != "b" {
		t.Error("fold_case match failed")
	}
	if !q.Fill() || q.Multi() {
		t.Error("Fill/Multi wrong")
	}
	q2 := &Question{Type: "fill", Answer: []string{"a"}, Options: []Option{{ID: "a", Text: "print(x)"}, {ID: "b", Text: "print( x )"}}}
	if q2.MatchFill("print(x)") != "a" || q2.MatchFill("print   ( x )") != "" {
		t.Error("inner spaces must only collapse, not vanish")
	}
}

func TestNormalize(t *testing.T) {
	if normalize("  Read-Access&nbsp;Geo\n Redundant  ") != "read-access geo redundant" {
		t.Errorf("normalize: %q", normalize("  Read-Access&nbsp;Geo\n Redundant  "))
	}
}

func TestLoadExams(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"data", "content/vendor/a/en", "content/vendor/b/en", "content/vendor/c/en"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for path, data := range map[string]string{
		"data/exam-registry.yaml":      "exams: [{id: a}, {id: b}, {id: c}]",
		"content/vendor/a/en/intro.md": "---\nexam: a\nlang: en\n---\n",
		"content/vendor/b/en/intro.md": "---\nexam: b\nlang: en\n---\n",
		"content/vendor/c/en/intro.md": "broken",
	} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	lib, err := LoadExams(root, []string{"a", " b "})
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.introList) != 2 || lib.Exam("c") == nil {
		t.Fatal("expected two intros and the complete registry")
	}
	if _, err := LoadExams(root, []string{"missing"}); err == nil {
		t.Fatal("unknown exam accepted")
	}
	if _, err := Load(root); err == nil {
		t.Fatal("full load missed malformed intro")
	}
}

func TestPackagedContent(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	if err := os.Mkdir(data, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "exam-registry.yaml"), []byte("exams: [{id: ex}]"), 0600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(data, "content.zip")
	if err := os.WriteFile(file, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root); err == nil {
		t.Fatal("corrupt archive accepted")
	}
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for name, body := range map[string]string{
		"content/vendor/ex/en/intro.md":           "---\nexam: ex\nlang: en\n---\nWelcome",
		"content/vendor/ex/en/lessons/example.md": "---\nexam: ex\nlang: en\nid: example\n---\nExample",
		"content/vendor/ex/en/questions/q.yaml":   goodQ,
		"content/_templates/invalid.md":           "broken",
	} {
		entry, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	lib, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.introList) != 1 || len(lib.Lessons) != 1 || len(lib.Questions) != 1 || lib.Questions[0].Path != "content/vendor/ex/en/questions/q.yaml" {
		t.Fatal("incorrect packaged catalog")
	}
	if err := os.Mkdir(filepath.Join(root, "content"), 0700); err != nil {
		t.Fatal(err)
	}
	updated, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Lessons) != 1 || len(updated.Questions) != 1 {
		t.Fatal("loose content from a previous installation hid the packaged catalog")
	}
}

func TestSourceURLAuthority(t *testing.T) {
	for _, raw := range []string{"https://user@docs.aws.amazon.com/", "https://learn.microsoft.com:1234/"} {
		if checkSourceURL(raw) == "" {
			t.Errorf("unexpected source authority %q", raw)
		}
	}
}
