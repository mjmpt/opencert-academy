package content

import "testing"

// The AZ-900 course follows the skills outline order, and every lesson is in it once.
func TestCourseOrder(t *testing.T) {
	lib, err := Load(projectRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	c := lib.Course("az-900", "en")
	if c == nil {
		t.Fatal("no course for az-900")
	}
	if len(c.Sections) != 3 {
		t.Fatalf("sections = %d, want 3", len(c.Sections))
	}
	if got := c.Sections[1].Modules[2].ID; got != "az900-2.3" {
		t.Errorf("module 2.3 is %q", got)
	}
	if len(c.Lessons) != len(lib.LessonsFor("az-900", "en")) {
		t.Errorf("course has %d lessons, library %d", len(c.Lessons), len(lib.LessonsFor("az-900", "en")))
	}
	seen := map[string]bool{}
	last := ""
	for i, l := range c.Lessons {
		if seen[l.ID] {
			t.Errorf("lesson %s listed twice", l.ID)
		}
		seen[l.ID] = true
		if c.Index(l.ID) != i {
			t.Errorf("Index(%s) = %d, want %d", l.ID, c.Index(l.ID), i)
		}
		if l.Minutes < 1 {
			t.Errorf("%s: reading time %d", l.ID, l.Minutes)
		}
		// Study order: the module number never goes back.
		_, m := c.ModuleOf(l.ID)
		if m == nil {
			t.Fatalf("%s has no module", l.ID)
		}
		if last != "" && naturalLess(m.Number, last) {
			t.Errorf("%s (module %s) comes after module %s", l.ID, m.Number, last)
		}
		last = m.Number
	}
	first, final := c.Lessons[0], c.Lessons[len(c.Lessons)-1]
	if c.Prev(first.ID) != nil || c.Next(final.ID) != nil {
		t.Error("first lesson has a previous one or last has a next one")
	}
	if len(c.Lessons) > 1 && c.Next(first.ID) != c.Lessons[1] {
		t.Error("Next of the first lesson is not the second")
	}
	if c.Index("nope") != -1 || c.Next("nope") != nil {
		t.Error("unknown lesson should have no position")
	}
}

// Checkpoints close blocks of three lessons inside each section; the last
// block of a section may be shorter. Every lesson is covered exactly once.
func TestCheckpoints(t *testing.T) {
	mk := func(ids ...string) []*Lesson {
		var out []*Lesson
		for _, id := range ids {
			out = append(out, &Lesson{ID: id})
		}
		return out
	}
	// Section 1 has 5 lessons, section 2 has 1.
	c := &Course{at: map[string]int{}}
	s1 := &Section{Modules: []*Module{{Lessons: mk("a", "b", "c", "d", "e")}}, Lessons: 5}
	s2 := &Section{Modules: []*Module{{Lessons: mk("f")}}, Lessons: 1}
	c.Sections = []*Section{s1, s2}
	for _, s := range c.Sections {
		for _, l := range s.Modules[0].Lessons {
			c.at[l.ID] = len(c.Lessons)
			c.Lessons = append(c.Lessons, l)
		}
	}
	want := map[string]string{"c": "abc", "e": "de", "f": "f"}
	nextAt := map[string]int{"a": 3, "b": 3, "d": 5}
	covered := map[string]int{}
	for _, l := range c.Lessons {
		covers, next := c.Checkpoint(l.ID)
		got := ""
		for _, x := range covers {
			got += x.ID
			covered[x.ID]++
		}
		if got != want[l.ID] {
			t.Errorf("Checkpoint(%s) covers %q, want %q", l.ID, got, want[l.ID])
		}
		if next != nextAt[l.ID] {
			t.Errorf("Checkpoint(%s) next at %d, want %d", l.ID, next, nextAt[l.ID])
		}
	}
	for _, l := range c.Lessons {
		if covered[l.ID] != 1 {
			t.Errorf("lesson %s covered %d times", l.ID, covered[l.ID])
		}
	}
	// Real course: every lesson belongs to exactly one checkpoint.
	lib, err := Load(projectRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range lib.Registry.Exams {
		rc := lib.Course(e.ID, "en")
		seen := map[string]int{}
		for _, l := range rc.Lessons {
			covers, _ := rc.Checkpoint(l.ID)
			if len(covers) > CheckpointEvery {
				t.Errorf("%s: checkpoint at %s covers %d lessons", e.ID, l.ID, len(covers))
			}
			for _, x := range covers {
				seen[x.ID]++
			}
		}
		for _, l := range rc.Lessons {
			if seen[l.ID] != 1 {
				t.Errorf("%s: lesson %s covered %d times", e.ID, l.ID, seen[l.ID])
			}
		}
	}
}

func TestQuestionsForObjective(t *testing.T) {
	lib, err := Load(projectRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	qs := lib.QuestionsForObjective("az-900", "az900-3.2", true)
	if len(qs) == 0 {
		t.Fatal("no questions for az900-3.2")
	}
	for _, q := range qs {
		ok := false
		for _, id := range q.ObjectiveIDs {
			if lib.ObjectiveOf(id) == "az900-3.2" {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%s is not tagged under az900-3.2", q.ID)
		}
	}
}
