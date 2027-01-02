// Package content loads the exam registry, lessons and questions from the
// project folder and checks them against the rules in docs/content-accuracy.md.
package content

import (
	"html/template"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Text is a YAML scalar kept as its literal text. The registry mixes numbers,
// dates and words ("not stated") in the same fields, so everything is read as text.
type Text string

func (t *Text) UnmarshalYAML(n *yaml.Node) error {
	*t = Text(n.Value)
	return nil
}

func (t Text) String() string { return string(t) }

// Int returns the leading integer in the text, or 0 when there is none.
func (t Text) Int() int {
	s := strings.TrimSpace(string(t))
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	v, _ := strconv.Atoi(s[:end])
	return v
}

type Registry struct {
	Checked Text   `yaml:"checked"`
	Exams   []Exam `yaml:"exams"`
}

type Exam struct {
	ID                string            `yaml:"id"`
	Vendor            string            `yaml:"vendor"`
	Name              string            `yaml:"name"`
	Code              Text              `yaml:"code"`
	Version           string            `yaml:"version"`
	TargetForContent  bool              `yaml:"target_for_content"`
	ExamLanguages     []string          `yaml:"exam_languages"`
	ArchivedLanguages map[string]string `yaml:"archived_languages"` // canonical language to last test date
	LanguageNotes     string            `yaml:"language_notes"`
	QuestionCount     Text              `yaml:"question_count"`
	DurationMinutes   Text              `yaml:"duration_minutes"`
	PassingScore      Text              `yaml:"passing_score"`
	Retirement        Text              `yaml:"retirement"`
	VersionNotes      string            `yaml:"version_notes"`
	Checked           Text              `yaml:"checked"`
	Sources           []string          `yaml:"sources"`
	Domains           []Domain          `yaml:"domains"`
	// Aliases are other names people type for the exam ("Azure Fundamentals",
	// "AZ900"). Search also matches the code, ID, name and vendor.
	Aliases []string `yaml:"aliases"`
	// Practice holds the numbers the simulation uses. Values the vendor does
	// not publish are close estimates, listed in Practice.Estimated.
	Practice Practice `yaml:"practice"`
	// Archetype selects the course's pedagogical profile (cloud-ops,
	// systems-cli, net-sec, dev-code, data-ai, gov-mgmt).
	Archetype string `yaml:"archetype"`
}

// Practice describes how a simulation of the exam is sized and scored.
type Practice struct {
	Questions int `yaml:"questions"`
	Minutes   int `yaml:"minutes"`
	// ScaleMin and ScaleMax bound the vendor's score scale (for example 100 and
	// 1000). Percent means the vendor reports a percentage instead.
	ScaleMin int  `yaml:"scale_min"`
	ScaleMax int  `yaml:"scale_max"`
	Pass     int  `yaml:"pass"`
	Percent  bool `yaml:"percent"`
	// Estimated names the values that are our estimate, not a vendor figure:
	// any of "questions", "minutes", "pass".
	Estimated []string `yaml:"estimated"`
	Note      string   `yaml:"note"`
}

// IsEstimate reports whether a practice value ("questions", "minutes",
// "pass") is an estimate.
func (p Practice) IsEstimate(field string) bool {
	for _, f := range p.Estimated {
		if f == field {
			return true
		}
	}
	return false
}

// SimQuestions is the number of questions in a full-length simulation.
func (e *Exam) SimQuestions() int {
	if e.Practice.Questions > 0 {
		return e.Practice.Questions
	}
	if n := e.QuestionCount.Int(); n > 0 {
		return n
	}
	return 50
}

// SimMinutes is the time limit of a full-length simulation.
func (e *Exam) SimMinutes() int {
	if e.Practice.Minutes > 0 {
		return e.Practice.Minutes
	}
	if n := e.DurationMinutes.Int(); n > 0 {
		return n
	}
	return 90
}

// Scale returns the score scale and passing mark used for results. Without
// practice data it falls back to a percentage with an estimated 70% pass mark.
func (e *Exam) Scale() (lo, hi, pass int, percent bool) {
	p := e.Practice
	if p.Percent || p.ScaleMax == 0 {
		pass = p.Pass
		if pass == 0 {
			pass = 70
		}
		return 0, 100, pass, true
	}
	return p.ScaleMin, p.ScaleMax, p.Pass, false
}

type Domain struct {
	ID         string      `yaml:"id"`
	Name       string      `yaml:"name"`
	Weight     Text        `yaml:"weight"`
	Objectives []Objective `yaml:"objectives"`
}

type Objective struct {
	ID     string  `yaml:"id"`
	Name   string  `yaml:"name"`
	Skills []Skill `yaml:"skills"`
}

type Skill struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
}

// WeightValue turns "25-30%", "~18%" or "24%" into a number (the midpoint of a
// range). It returns 0 when the vendor publishes no weight.
func (d Domain) WeightValue() float64 {
	s := strings.NewReplacer("%", "", "~", "", " ", "").Replace(string(d.Weight))
	parts := strings.SplitN(s, "-", 2)
	a, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0
	}
	if len(parts) == 2 {
		if b, err := strconv.ParseFloat(parts[1], 64); err == nil {
			return (a + b) / 2
		}
	}
	return a
}

type Source struct {
	URL     string `yaml:"url"`
	Title   string `yaml:"title"`
	Checked Text   `yaml:"checked"`
	// Expect lists short phrases the cited page must contain. `oca check -links`
	// fetches the page and fails when one is missing, which catches pages that
	// moved, were rewritten or never said what the item claims.
	Expect []string `yaml:"expect"`
}

type Reviewer struct {
	By   string `yaml:"by"`
	Date Text   `yaml:"date"`
}

type Review struct {
	Expert Reviewer `yaml:"expert"`
	Second Reviewer `yaml:"second"`
}

// Lesson is one Markdown lesson in one language.
type Lesson struct {
	reviewText   string
	ID           string   `yaml:"id"`
	Exam         string   `yaml:"exam"`
	ExamVersion  string   `yaml:"exam_version"`
	ObjectiveIDs []string `yaml:"objective_ids"`
	Lang         string   `yaml:"lang"`
	Title        string   `yaml:"title"`
	Summary      string   `yaml:"summary"`
	Origin       string   `yaml:"origin"`
	Sources      []Source `yaml:"sources"`
	Review       Review   `yaml:"review"`
	Status       string   `yaml:"status"`
	Archetype    string   `yaml:"archetype"`

	Path           string        `yaml:"-"`
	HTML           template.HTML `yaml:"-"`
	Minutes        int           `yaml:"-"` // estimated reading time
	HasInteractive bool          `yaml:"-"` // embeds walkthrough or lab widget
	FigureRefs     []string      `yaml:"-"` // /static/course/... paths referenced
	WidgetIDs      []string      `yaml:"-"` // walkthrough/lab IDs checked for uniqueness
	Labs           []LabRef      `yaml:"-"` // rendered oca-lab IDs and titles
	WidgetProblems []string      `yaml:"-"` // schema or attribution issues checked by lib.Check
}

// LabRef identifies a rendered interactive lab in a lesson.
type LabRef struct {
	branch map[string]branchNodeSpec
	ID     string
	Title  string
}

// CourseAsset is one shared media or data file under content/<vendor>/<exam>/assets/.
// Exported once per exam under /static/course/<exam>/<name> and shared across all languages.
type CourseAsset struct {
	Exam string
	Name string
	Path string
	Data []byte
}

type Option struct {
	ID   string `yaml:"id"`
	Text string `yaml:"text"`
}

type Explanation struct {
	Correct string            `yaml:"correct"`
	Wrong   map[string]string `yaml:"wrong"`
}

// Question is one practice item in one language.
type Question struct {
	ID               string   `yaml:"id"`
	Exam             string   `yaml:"exam"`
	ExamVersion      string   `yaml:"exam_version"`
	ObjectiveIDs     []string `yaml:"objective_ids"`
	Type             string   `yaml:"type"`
	DifficultyTarget string   `yaml:"difficulty_target"`
	Origin           string   `yaml:"origin"`
	Lang             string   `yaml:"lang"`
	Scenario         string   `yaml:"scenario"`
	Question         string   `yaml:"question"`
	Options          []Option `yaml:"options"`
	Answer           []string `yaml:"answer"`
	// Accept lists other spellings that count as the right answer of a
	// "fill" item (the right option's text always counts). FoldCase makes
	// the match ignore letter case; code answers keep it off.
	Accept      []string    `yaml:"accept"`
	FoldCase    bool        `yaml:"fold_case"`
	Explanation Explanation `yaml:"explanation"`
	Sources     []Source    `yaml:"sources"`
	Review      Review      `yaml:"review"`
	Status      string      `yaml:"status"`
	// SavedAttemptsOnly keeps a previously published item available for replay
	// after a materially different replacement is assigned a new question ID.
	SavedAttemptsOnly bool `yaml:"saved_attempts_only,omitempty"`
	// Withdrawn marks a saved question whose historical key is no longer valid.
	Withdrawn bool `yaml:"withdrawn,omitempty"`
	// Translations records review state per language, e.g.
	// pt-br: { status: machine, reviewed_by: "" }.
	Translations map[string]TranslationState `yaml:"translations"`

	Path string `yaml:"-"`
}

type TranslationState struct {
	Status     string `yaml:"status"`
	ReviewedBy string `yaml:"reviewed_by"`
}

// IsCorrect reports whether the picked option IDs match the answer exactly.
func (q *Question) IsCorrect(picked []string) bool {
	if q.Withdrawn || len(picked) != len(q.Answer) {
		return false
	}
	want := map[string]bool{}
	for _, a := range q.Answer {
		want[a] = true
	}
	for _, p := range picked {
		if !want[p] {
			return false
		}
		delete(want, p)
	}
	return len(want) == 0
}

// Multi reports whether more than one option can be picked.
func (q *Question) Multi() bool { return q.Type == "multi" }

// Fill reports whether the learner types the answer. The options then serve
// as the autocomplete list, and exactly one of them is the answer.
func (q *Question) Fill() bool { return q.Type == "fill" }

// FillNorm trims the text and collapses inner white space, and folds case
// when the item asks for it. Pages and the static site use the same rule.
func (q *Question) FillNorm(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if q.FoldCase {
		s = strings.ToLower(s)
	}
	return s
}

// MatchFill maps typed text to an option ID: an option whose text matches,
// or the answer when the text matches one of the accepted spellings. It
// returns "" when nothing matches (the answer then counts as wrong).
func (q *Question) MatchFill(typed string) string {
	t := q.FillNorm(typed)
	if t == "" {
		return ""
	}
	for _, o := range q.Options {
		if q.FillNorm(o.Text) == t {
			return o.ID
		}
	}
	for _, a := range q.Accept {
		if q.FillNorm(a) == t && len(q.Answer) == 1 {
			return q.Answer[0]
		}
	}
	return ""
}
