package content

import (
	"strconv"
)

// wordsPerMinute sets the reading-time estimate for lessons. This is study
// pace for technical text with tables and commands, well below the usual 230
// for skimming prose. cjkCharsPerMinute is the equivalent study pace for
// unspaced CJK characters (Han, Hiragana, Katakana).
const (
	wordsPerMinute    = 120
	cjkCharsPerMinute = 400
)

// Module is one exam objective and the lessons that teach it, in study order.
type Module struct {
	Number  string // "1.2": domain position and objective position
	ID      string // objective ID, or the domain ID when the vendor lists no objectives
	Name    string
	Skills  []Skill
	Lessons []*Lesson
	Minutes int
}

// Section is one exam domain.
type Section struct {
	Number  string
	Domain  *Domain
	Modules []*Module
	Lessons int
	Minutes int
}

// Course is an exam's lessons arranged like the vendor's skills outline:
// domain, then objective, then lesson ID.
type Course struct {
	Exam     *Exam
	Sections []*Section
	Lessons  []*Lesson // every lesson, in study order
	Minutes  int

	at map[string]int // lesson ID -> index in Lessons
}

// Course builds the study path for an exam in one language (English where a
// lesson has no translation). Retired lessons are left out.
func (lib *Library) Course(examID, lang string) *Course {
	e := lib.Exam(examID)
	if e == nil {
		return nil
	}
	byObjective := map[string][]*Lesson{}
	byDomain := map[string][]*Lesson{}
	var loose []*Lesson
	for _, l := range lib.LessonsFor(examID, lang) {
		if l.Status == "retired" {
			continue
		}
		var ref objRef
		if len(l.ObjectiveIDs) > 0 {
			ref = lib.objectives[l.ObjectiveIDs[0]]
		}
		switch {
		case ref.Objective != "":
			byObjective[ref.Objective] = append(byObjective[ref.Objective], l)
		case ref.Domain != "":
			byDomain[ref.Domain] = append(byDomain[ref.Domain], l)
		default:
			loose = append(loose, l)
		}
	}
	c := &Course{Exam: e, at: map[string]int{}}
	for di := range e.Domains {
		// Keep the shared registry immutable across simultaneous page requests.
		d := e.Domains[di]
		d.Name = lib.DomainName(e.ID, lang, d.ID, d.Name)
		sec := &Section{Number: strconv.Itoa(di + 1), Domain: &d}
		if len(d.Objectives) == 0 {
			sec.Modules = append(sec.Modules, &Module{Number: sec.Number, ID: d.ID, Name: d.Name})
		}
		for oi := range d.Objectives {
			o := &d.Objectives[oi]
			sec.Modules = append(sec.Modules, &Module{
				Number: sec.Number + "." + strconv.Itoa(oi+1), ID: o.ID, Name: o.Name,
				Skills: o.Skills, Lessons: byObjective[o.ID],
			})
		}
		// Lessons tagged only with a domain open that domain's first module.
		first := sec.Modules[0]
		first.Lessons = append(append([]*Lesson{}, byDomain[d.ID]...), first.Lessons...)
		c.Sections = append(c.Sections, sec)
	}
	if len(loose) > 0 && len(c.Sections) > 0 {
		last := c.Sections[len(c.Sections)-1]
		m := last.Modules[len(last.Modules)-1]
		m.Lessons = append(m.Lessons, loose...)
	}
	for _, sec := range c.Sections {
		for _, m := range sec.Modules {
			for _, l := range m.Lessons {
				m.Minutes += l.Minutes
				c.at[l.ID] = len(c.Lessons)
				c.Lessons = append(c.Lessons, l)
			}
			sec.Lessons += len(m.Lessons)
			sec.Minutes += m.Minutes
		}
		c.Minutes += sec.Minutes
	}
	return c
}

// Index returns the position of a lesson in the study order, or -1.
func (c *Course) Index(lessonID string) int {
	if i, ok := c.at[lessonID]; ok {
		return i
	}
	return -1
}

// Prev and Next return the neighbours of a lesson in study order, or nil.
func (c *Course) Prev(lessonID string) *Lesson {
	if i := c.Index(lessonID); i > 0 {
		return c.Lessons[i-1]
	}
	return nil
}

func (c *Course) Next(lessonID string) *Lesson {
	if i := c.Index(lessonID); i >= 0 && i+1 < len(c.Lessons) {
		return c.Lessons[i+1]
	}
	return nil
}

// ModuleOf returns the section and module that hold a lesson.
func (c *Course) ModuleOf(lessonID string) (*Section, *Module) {
	for _, sec := range c.Sections {
		for _, m := range sec.Modules {
			for _, l := range m.Lessons {
				if l.ID == lessonID {
					return sec, m
				}
			}
		}
	}
	return nil, nil
}

// CheckpointEvery is the number of lessons between checkpoint quizzes.
const CheckpointEvery = 3

// Checkpoint returns the lessons a checkpoint quiz covers when lessonID ends a
// block: every third lesson inside a section, and the last lesson of a
// section (which closes a shorter block). For any other lesson it returns nil
// and the study position of the lesson that carries the next checkpoint
// (1-based).
func (c *Course) Checkpoint(lessonID string) (covers []*Lesson, nextAt int) {
	start := 0
	for _, sec := range c.Sections {
		end := start + sec.Lessons
		i := c.Index(lessonID)
		if i >= start && i < end {
			k := i - start // position inside the section
			blockEnd := start + (k/CheckpointEvery+1)*CheckpointEvery - 1
			if blockEnd > end-1 {
				blockEnd = end - 1
			}
			if i == blockEnd {
				from := start + (k/CheckpointEvery)*CheckpointEvery
				return append([]*Lesson{}, c.Lessons[from:i+1]...), 0
			}
			return nil, blockEnd + 1
		}
		start = end
	}
	return nil, 0
}

// HasCheckpoint reports whether the lesson carries a checkpoint quiz.
func (c *Course) HasCheckpoint(lessonID string) bool {
	covers, _ := c.Checkpoint(lessonID)
	return covers != nil
}

// ModuleCount is the number of modules that have at least one lesson.
func (c *Course) ModuleCount() int {
	n := 0
	for _, sec := range c.Sections {
		for _, m := range sec.Modules {
			if len(m.Lessons) > 0 {
				n++
			}
		}
	}
	return n
}

// QuestionsForObjective lists pool questions (see QuestionPool) tagged with
// the given objective or with any skill under it.
func (lib *Library) QuestionsForObjective(exam, objective string, allowDrafts bool) []*Question {
	var out []*Question
	for _, q := range lib.QuestionPool(exam, allowDrafts) {
		for _, id := range q.ObjectiveIDs {
			if id == objective || lib.objectives[id].Objective == objective {
				out = append(out, q)
				break
			}
		}
	}
	return out
}
