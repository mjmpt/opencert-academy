package content

import (
	"archive/zip"
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"gopkg.in/yaml.v3"
)

// Library holds everything loaded from the project folder.
type Library struct {
	Root      string
	Registry  Registry
	Lessons   []*Lesson
	Questions []*Question
	Assets    []CourseAsset
	Paths     *Paths // certification paths from data/paths.yaml; nil when the file is absent

	// Read-only indices built after translation inheritance. Preserve the
	// sorted input order for fallbacks, checkpoints and simulation seeding.
	lessonsByExam map[string][]*Lesson
	assetsByExam  map[string][]CourseAsset
	assetByURL    map[string]CourseAsset
	questionsByID map[string][]*Question
	englishByExam map[string][]*Question
	exams         map[string]*Exam
	objectives    map[string]objRef // objective or skill ID -> where it sits
	intros        map[string]*Intro // "exam/lang"
	introList     []*Intro
}

type objRef struct {
	Exam      string
	Domain    string
	Objective string // "" for a domain ID
	Name      string
}

// Load reads data/exam-registry.yaml and every lesson and question under content/.
// Folders whose name starts with "_" (templates) are skipped.
func Load(root string) (*Library, error) {
	return LoadExams(root, nil)
}

// LoadExams keeps the complete registry and path graph, but only walks the
// selected content/<vendor>/<exam> trees. An empty selection loads everything.
func LoadExams(root string, ids []string) (*Library, error) {
	lib := &Library{Root: root, intros: map[string]*Intro{}}
	raw, err := os.ReadFile(filepath.Join(root, "data", "exam-registry.yaml"))
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(raw, &lib.Registry); err != nil {
		return nil, fmt.Errorf("exam registry: %w", err)
	}
	// A file-level verification date applies only to its own entries.
	for i := range lib.Registry.Exams {
		if lib.Registry.Exams[i].Checked == "" {
			lib.Registry.Exams[i].Checked = lib.Registry.Checked
		}
	}
	// More exams may live in data/exams/*.yaml, one file per exam or vendor,
	// each with the same top-level "exams:" list. Files load in name order.
	extra, _ := filepath.Glob(filepath.Join(root, "data", "exams", "*.yaml"))
	sort.Strings(extra)
	for _, f := range extra {
		raw, err := os.ReadFile(f) // #nosec G304 -- path from a glob inside the project folder
		if err != nil {
			return nil, err
		}
		var part Registry
		if err := yaml.Unmarshal(raw, &part); err != nil {
			return nil, fmt.Errorf("exam registry %s: %w", filepath.Base(f), err)
		}
		for _, e := range part.Exams {
			if e.Checked == "" {
				e.Checked = part.Checked
			}
			for _, have := range lib.Registry.Exams {
				if have.ID == e.ID {
					return nil, fmt.Errorf("exam registry %s: exam %q is defined twice", filepath.Base(f), e.ID)
				}
			}
			lib.Registry.Exams = append(lib.Registry.Exams, e)
		}
	}
	lib.index()
	if lib.Paths, err = loadPaths(root, lib.exams); err != nil {
		return nil, err
	}

	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if lib.Exam(id) == nil {
			return nil, fmt.Errorf("unknown exam %q", id)
		}
		selected[id] = true
	}
	// Desktop packages store the same tree in a single archive. Read it
	// directly so installation and startup never need to extract files.
	// A portable upgrade may leave an older loose content tree in place.
	var tree fs.FS = os.DirFS(root)
	archive, err := zip.OpenReader(filepath.Join(root, "data", "content.zip"))
	if err == nil {
		defer archive.Close()
		tree = archive
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("open packaged course content: %w", err)
	}
	md := Markdown()
	err = fs.WalkDir(tree, "content", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), "_") || (len(selected) > 0 && path.Dir(path.Dir(rel)) == "content" && !selected[d.Name()]) {
				return fs.SkipDir
			}
			return nil
		}
		// The course authoring instructions are not a lesson.
		if rel == "content/AGENTS.md" {
			return nil
		}
		ext := strings.ToLower(path.Ext(rel))
		// Shared per-exam visual assets live under content/<vendor>/<exam>/assets/<file>.
		parts := strings.Split(rel, "/")
		if len(parts) == 5 && parts[0] == "content" && parts[3] == "assets" {
			raw, err := fs.ReadFile(tree, rel)
			if err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
			lib.Assets = append(lib.Assets, CourseAsset{Exam: parts[2], Name: parts[4], Path: rel, Data: raw})
			return nil
		}
		if ext != ".md" && ext != ".yaml" && ext != ".yml" {
			return nil
		}
		raw, err := fs.ReadFile(tree, rel)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if d.Name() == "intro.md" {
			in, err := loadIntro(raw, md)
			if err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
			in.Path = rel
			lib.introList = append(lib.introList, in)
			lib.intros[in.Exam+"/"+in.Lang] = in
			return nil
		}
		switch ext {
		case ".md":
			l, err := loadLesson(raw, md)
			if err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
			l.Path = rel
			lib.Lessons = append(lib.Lessons, l)
		case ".yaml", ".yml":
			q, err := loadQuestion(raw)
			if err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
			q.Path = rel
			lib.Questions = append(lib.Questions, q)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(lib.Lessons, func(i, j int) bool { return naturalLess(lib.Lessons[i].ID, lib.Lessons[j].ID) })
	sort.Slice(lib.Questions, func(i, j int) bool { return lib.Questions[i].ID < lib.Questions[j].ID })
	lib.inheritTranslations()
	lib.lessonsByExam = make(map[string][]*Lesson)
	lib.assetsByExam = make(map[string][]CourseAsset)
	lib.assetByURL = make(map[string]CourseAsset)
	lib.questionsByID = make(map[string][]*Question)
	lib.englishByExam = make(map[string][]*Question)
	sort.Slice(lib.Assets, func(i, j int) bool { return lib.Assets[i].Path < lib.Assets[j].Path })
	for _, a := range lib.Assets {
		lib.assetsByExam[a.Exam] = append(lib.assetsByExam[a.Exam], a)
		lib.assetByURL["/static/course/"+a.Exam+"/"+a.Name] = a
	}
	for _, l := range lib.Lessons {
		lib.lessonsByExam[l.Exam] = append(lib.lessonsByExam[l.Exam], l)
	}
	for _, q := range lib.Questions {
		lib.questionsByID[q.ID] = append(lib.questionsByID[q.ID], q)
		if q.Lang == "en" {
			lib.englishByExam[q.Exam] = append(lib.englishByExam[q.Exam], q)
		}
	}
	return lib, nil
}

// inheritTranslations fills the fields a translation file leaves out from its
// English item: facts that do not change with the language (exam version,
// objectives, type, answer key, sources, review state). A translation then
// only has to carry the translated text, and it can never drift from the
// English answer key. Fields the translation sets itself are kept.
func (lib *Library) inheritTranslations() {
	enQ := map[string]*Question{}
	for _, q := range lib.Questions {
		if q.Lang == "en" {
			enQ[q.ID] = q
		}
	}
	for _, q := range lib.Questions {
		b := enQ[q.ID]
		if q.Lang == "en" || b == nil {
			continue
		}
		if q.Exam == "" {
			q.Exam = b.Exam
		}
		if q.ExamVersion == "" {
			q.ExamVersion = b.ExamVersion
		}
		if len(q.ObjectiveIDs) == 0 {
			q.ObjectiveIDs = b.ObjectiveIDs
		}
		q.SavedAttemptsOnly = b.SavedAttemptsOnly
		q.Withdrawn = b.Withdrawn
		if q.Type == "" {
			q.Type = b.Type
		}
		if q.DifficultyTarget == "" {
			q.DifficultyTarget = b.DifficultyTarget
		}
		if q.Origin == "" {
			q.Origin = b.Origin
		}
		if len(q.Answer) == 0 {
			q.Answer = b.Answer
		}
		if len(q.Accept) == 0 {
			q.Accept = b.Accept
		}
		if q.Type == "fill" {
			q.FoldCase = b.FoldCase
		}
		if len(q.Sources) == 0 {
			q.Sources = b.Sources
		}
		if !requiresReview(q.Exam, q.Lang) && q.Review == (Review{}) {
			q.Review = b.Review
		}
		if q.Status == "" {
			q.Status = b.Status
			if requiresReview(q.Exam, q.Lang) && b.Status == "published" {
				q.Status = "draft"
			}
		}
	}
	enL := map[string]*Lesson{}
	for _, l := range lib.Lessons {
		if l.Lang == "en" {
			enL[l.Exam+"/"+l.ID] = l
		}
	}
	for _, l := range lib.Lessons {
		b := enL[l.Exam+"/"+l.ID]
		if l.Lang == "en" || b == nil {
			continue
		}
		if l.ExamVersion == "" {
			l.ExamVersion = b.ExamVersion
		}
		if len(l.ObjectiveIDs) == 0 {
			l.ObjectiveIDs = b.ObjectiveIDs
		}
		if l.Origin == "" {
			l.Origin = b.Origin
		}
		if len(l.Sources) == 0 {
			l.Sources = b.Sources
		}
		if !requiresReview(l.Exam, l.Lang) && l.Review == (Review{}) {
			l.Review = b.Review
		}
		if l.Status == "" {
			l.Status = b.Status
			if requiresReview(l.Exam, l.Lang) && b.Status == "published" {
				l.Status = "draft"
			}
		}
	}
}

func (lib *Library) index() {
	lib.exams = map[string]*Exam{}
	lib.objectives = map[string]objRef{}
	for i := range lib.Registry.Exams {
		e := &lib.Registry.Exams[i]
		lib.exams[e.ID] = e
		for _, d := range e.Domains {
			lib.objectives[d.ID] = objRef{e.ID, d.ID, "", d.Name}
			for _, o := range d.Objectives {
				lib.objectives[o.ID] = objRef{e.ID, d.ID, o.ID, o.Name}
				for _, s := range o.Skills {
					lib.objectives[s.ID] = objRef{e.ID, d.ID, o.ID, s.Name}
				}
			}
		}
	}
}

func (lib *Library) Exam(id string) *Exam { return lib.exams[id] }

// CourseAssets lists the shared assets belonging to one exam.
func (lib *Library) CourseAssets(exam string) []CourseAsset { return lib.assetsByExam[exam] }

// CourseAssetByURL looks up a shared course asset by its /static/course/<exam>/<file> URL.
func (lib *Library) CourseAssetByURL(u string) (CourseAsset, bool) {
	a, ok := lib.assetByURL[u]
	return a, ok
}

// DomainOf returns the domain ID an objective or skill belongs to, or "".
func (lib *Library) DomainOf(objectiveID string) string { return lib.objectives[objectiveID].Domain }

// ObjectiveName returns the vendor wording for an objective or skill ID.
func (lib *Library) ObjectiveName(id string) string { return lib.objectives[id].Name }

// ObjectiveOf returns the objective a skill or objective ID sits under, or ""
// for a domain ID or an unknown ID.
func (lib *Library) ObjectiveOf(id string) string { return lib.objectives[id].Objective }

// LessonsFor lists lessons for an exam in the given language. Where a lesson has
// no translation, the English version is returned in its place.
func (lib *Library) LessonsFor(exam, lang string) []*Lesson {
	var out []*Lesson
	seen := map[string]bool{}
	for _, l := range lib.lessonsByExam[exam] {
		if l.Lang == lang {
			out = append(out, l)
			seen[l.ID] = true
		}
	}
	for _, l := range lib.lessonsByExam[exam] {
		if l.Lang == "en" && !seen[l.ID] {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return naturalLess(out[i].ID, out[j].ID) })
	return out
}

// CourseLangs lists the languages an exam's lessons are written in, English
// first, then in the order of LangOrder. A language counts once it has at
// least one lesson; the course page says where lessons fall back to English.
func (lib *Library) CourseLangs(exam string) []string {
	have := map[string]bool{}
	for _, l := range lib.lessonsByExam[exam] {
		if l.Status != "retired" {
			have[l.Lang] = true
		}
	}
	var out []string
	for _, lang := range LangOrder {
		if have[lang] {
			out = append(out, lang)
		}
	}
	return out
}

// Lesson finds one lesson, falling back to English.
func (lib *Library) Lesson(exam, id, lang string) *Lesson {
	var fallback *Lesson
	for _, l := range lib.lessonsByExam[exam] {
		if l.ID == id {
			if l.Lang == lang {
				return l
			}
			if l.Lang == "en" {
				fallback = l
			}
		}
	}
	return fallback
}

// Question finds one question by ID, preferring the given language.
func (lib *Library) Question(id, lang string) *Question {
	var fallback *Question
	for _, q := range lib.questionsByID[id] {
		if q.Lang == lang {
			return q
		}
		if q.Lang == "en" {
			fallback = q
		}
	}
	return fallback
}

// QuestionPool lists the questions usable in a simulation: English base items
// with status published (or draft and in-review too, when drafts are allowed).
// Items flagged needs-recheck or retired never appear.
func (lib *Library) QuestionPool(exam string, allowDrafts bool) []*Question {
	var out []*Question
	for _, q := range lib.englishByExam[exam] {
		if q.SavedAttemptsOnly {
			continue
		}
		switch q.Status {
		case "published":
			out = append(out, q)
		case "draft", "in-review":
			if allowDrafts {
				out = append(out, q)
			}
		}
	}
	return out
}

// SavedQuestions supplies only reviewed, published items kept for existing
// attempts. Drafts, retired items and questions awaiting recheck stay out.
func (lib *Library) SavedQuestions(exam string) []*Question {
	var out []*Question
	for _, q := range lib.englishByExam[exam] {
		if q.SavedAttemptsOnly && q.Status == "published" {
			out = append(out, q)
		}
	}
	return out
}

func loadLesson(raw []byte, md goldmark.Markdown) (*Lesson, error) {
	raw = bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(raw, []byte("---\n")) {
		return nil, fmt.Errorf("missing front matter")
	}
	end := bytes.Index(raw[4:], []byte("\n---\n"))
	if end < 0 {
		return nil, fmt.Errorf("front matter not closed")
	}
	front, body := raw[4:4+end], raw[4+end+5:]
	l := &Lesson{}
	if err := yaml.Unmarshal(front, l); err != nil {
		return nil, fmt.Errorf("front matter: %w", err)
	}
	// The "Sources" stub at the end of a lesson file only points to the front
	// matter; the page lists the sources itself, so the stub is dropped.
	body = bytes.TrimRight(body, " \n")
	if i := bytes.LastIndex(body, []byte("\n## Sources\n")); i >= 0 && len(bytes.TrimSpace(body[i+len("\n## Sources\n"):])) < 80 {
		body = body[:i+1]
	}
	// Without html.WithUnsafe, goldmark drops raw HTML and javascript:/vbscript:
	// links, so lesson files cannot inject markup or script.
	rendered, err := renderLessonBody(body, md)
	if err != nil {
		return nil, err
	}
	l.HTML = template.HTML(rendered.HTML) // #nosec G203 -- goldmark safe mode + escaped directive markup
	l.HasInteractive = rendered.HasInteractive
	l.FigureRefs = rendered.FigureRefs
	l.WidgetIDs = rendered.WidgetIDs
	l.Labs = rendered.Labs
	l.WidgetProblems = rendered.Problems
	if requiresReview(l.Exam, l.Lang) {
		l.reviewText = l.Title + "\n" + l.Summary + "\n" + rendered.PlainWords
		for _, lab := range l.Labs {
			for _, node := range lab.branch {
				l.reviewText += "\n" + node.Prompt
				for _, choice := range node.Choices {
					l.reviewText += "\n" + choice.Label + "\n" + choice.Outcome + "\n" + choice.Explain
				}
			}
		}
	}
	l.Minutes = readingMinutes(rendered.PlainWords)
	return l, nil
}

// readingMinutes estimates study time for a lesson body, counting unspaced CJK
// characters (Han, Hiragana, Katakana) at cjkCharsPerMinute alongside
// whitespace-delimited non-CJK words at wordsPerMinute.
func readingMinutes(body string) int {
	var words, cjkChars int
	inWord := false
	for _, r := range body {
		switch {
		case isCJKRune(r):
			cjkChars++
			inWord = false
		case unicode.IsSpace(r) || isCJKPunct(r):
			inWord = false
		default:
			if !inWord {
				words++
				inWord = true
			}
		}
	}
	mins := float64(words)/wordsPerMinute + float64(cjkChars)/cjkCharsPerMinute
	return max(1, int(math.Round(mins)))
}

func isCJKRune(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) || r == '\u30fc'
}

func isCJKPunct(r rune) bool {
	return (r >= 0x3000 && r <= 0x303f) || (r >= 0xff00 && r <= 0xffef)
}

func loadQuestion(raw []byte) (*Question, error) {
	q := &Question{}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(q); err != nil {
		return nil, err
	}
	trim := func(s *string) { *s = strings.TrimSpace(*s) }
	trim(&q.Scenario)
	trim(&q.Question)
	trim(&q.Explanation.Correct)
	for k, v := range q.Explanation.Wrong {
		q.Explanation.Wrong[k] = strings.TrimSpace(v)
	}
	return q, nil
}

// naturalLess sorts "az900-l-1.10" after "az900-l-1.9".
func naturalLess(a, b string) bool {
	for a != "" && b != "" {
		ca, cb := a[0], b[0]
		if isDigit(ca) && isDigit(cb) {
			na, ra := leadingNum(a)
			nb, rb := leadingNum(b)
			if na != nb {
				return na < nb
			}
			a, b = ra, rb
			continue
		}
		if ca != cb {
			return ca < cb
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func leadingNum(s string) (int, string) {
	n, i := 0, 0
	for i < len(s) && isDigit(s[i]) {
		n = n*10 + int(s[i]-'0')
		i++
	}
	return n, s[i:]
}

// calloutSections wraps the first lesson section (the scenario) and the
// fifth (the exam focus) in a callout div, so the two parts a reader scans
// for stand apart from the prose. Sections are counted by h2 headings, not
// matched by text, because the headings are translated. The depth standard
// fixes the order: Scenario, What you need to know, How it works in
// practice, Common pitfalls, Exam focus, Summary. HTML without five h2
// headings is returned unchanged.
func calloutSections(html string) string {
	var starts []int
	for i := 0; i < len(html); {
		j := strings.Index(html[i:], "<h2")
		if j < 0 {
			break
		}
		at := i + j
		// A heading tag continues with a space, ">" or a newline after "<h2".
		if at+3 < len(html) {
			c := html[at+3]
			if c == ' ' || c == '>' || c == '\n' || c == '\t' {
				starts = append(starts, at)
				i = at + 3
				continue
			}
		}
		i = at + 3
	}
	if len(starts) < 5 {
		return html
	}
	wrap := func(at int, class string) {
		end := len(html)
		for _, s := range starts {
			if s > at {
				end = s
				break
			}
		}
		html = html[:at] + `<div class="` + class + `">` + html[at:end] + "</div>" + html[end:]
		// Starts after the wrapped section shift by the added markup length.
		delta := len(class) + len(`<div class=""></div>`)
		for k, s := range starts {
			if s > at {
				starts[k] = s + delta
			}
		}
	}
	wrap(starts[4], "callout-exam")
	wrap(starts[0], "callout-scenario")
	return html
}

// Markdown returns the renderer for lessons and intros. Table alignment
// becomes an align attribute, never a style attribute: the CSP allows no
// inline styles, and style.css maps align to text-align.
func Markdown() goldmark.Markdown {
	return goldmark.New(goldmark.WithExtensions(extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute))))
}
