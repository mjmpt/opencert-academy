package sim

import (
	"maps"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"opencertacademy.com/oca/internal/content"
)

func TestAllocateFollowsWeights(t *testing.T) {
	domains := []content.Domain{
		{ID: "a", Weight: "25-30%"}, // 27.5
		{ID: "b", Weight: "35-40%"}, // 37.5
		{ID: "c", Weight: "30-35%"}, // 32.5
	}
	got := Allocate(domains, 40)
	total := 0
	for _, n := range got {
		total += n
	}
	if total != 40 {
		t.Fatalf("allocated %d, want 40", total)
	}
	if got["b"] < got["c"] || got["c"] < got["a"] {
		t.Errorf("allocation does not follow weights: %v", got)
	}
}

func TestAllocateWithoutWeights(t *testing.T) {
	domains := []content.Domain{{ID: "a", Weight: "not stated"}, {ID: "b"}, {ID: "c"}}
	got := Allocate(domains, 9)
	for _, id := range []string{"a", "b", "c"} {
		if got[id] != 3 {
			t.Errorf("even split expected, got %v", got)
		}
	}
}

func TestAllocateCappedSharesTheGap(t *testing.T) {
	domains := []content.Domain{
		{ID: "a", Weight: "50%"},
		{ID: "b", Weight: "30%"},
		{ID: "c", Weight: "20%"},
	}
	// a would get 50 of 100 but holds only 20; the other 30 go to b and c 3:2.
	got := AllocateCapped(domains, 100, map[string]int{"a": 20, "b": 100, "c": 100})
	if got["a"] != 20 || got["b"] != 48 || got["c"] != 32 {
		t.Errorf("got %v, want a=20 b=48 c=32", got)
	}
	// Without shortages it matches Allocate.
	plain := Allocate(domains, 40)
	capped := AllocateCapped(domains, 40, map[string]int{"a": 99, "b": 99, "c": 99})
	for _, d := range domains {
		if plain[d.ID] != capped[d.ID] {
			t.Errorf("%s: capped %d, plain %d", d.ID, capped[d.ID], plain[d.ID])
		}
	}
	// A domain with no questions gets none; total supply below size caps all.
	got = AllocateCapped(domains, 10, map[string]int{"b": 3, "c": 2})
	if got["a"] != 0 || got["b"] != 3 || got["c"] != 2 {
		t.Errorf("got %v", got)
	}
}

// topicOf returns the domain and objective Build files a question under.
func topicOf(lib *content.Library, q *content.Question) (string, string) {
	if len(q.ObjectiveIDs) == 0 {
		return "", ""
	}
	obj := lib.ObjectiveOf(q.ObjectiveIDs[0])
	if obj == "" {
		obj = q.ObjectiveIDs[0]
	}
	return lib.DomainOf(q.ObjectiveIDs[0]), obj
}

// TestBuildBalanceAllExams checks every exam in the catalog: domain counts
// follow the vendor weights (capped by what each domain holds), objectives
// inside a domain differ by at most one unless one ran out, and a second
// attempt prefers questions the first one did not use.
func TestBuildBalanceAllExams(t *testing.T) {
	lib := loadLib(t)
	for i := range lib.Registry.Exams {
		e := lib.Exam(lib.Registry.Exams[i].ID)
		if e == nil {
			continue
		}
		pool := lib.QuestionPool(e.ID, true)
		if len(pool) == 0 {
			continue
		}
		byID := map[string]*content.Question{}
		supply := map[string]int{}
		objSupply := map[string]int{}
		for _, q := range pool {
			byID[q.ID] = q
			d, o := topicOf(lib, q)
			supply[d]++
			objSupply[o]++
		}
		plan := Build(lib, e, pool, rand.New(rand.NewPCG(7, 9)), nil)
		size := min(e.SimQuestions(), len(pool))
		if len(plan.QuestionIDs) != size {
			t.Errorf("%s: %d questions, want %d", e.ID, len(plan.QuestionIDs), size)
			continue
		}
		want := AllocateCapped(e.Domains, size, supply)
		gotD := map[string]int{}
		gotO := map[string]int{}
		objDomain := map[string]string{}
		for _, id := range plan.QuestionIDs {
			d, o := topicOf(lib, byID[id])
			gotD[d]++
			gotO[o]++
			objDomain[o] = d
		}
		for _, d := range e.Domains {
			if gotD[d.ID] != want[d.ID] {
				t.Errorf("%s domain %s: %d questions, want %d (weight %q)", e.ID, d.ID, gotD[d.ID], want[d.ID], d.Weight)
			}
		}
		// Objectives of one domain: any two differ by at most one, unless
		// the smaller one has no questions left.
		for o1, n1 := range gotO {
			for o2, n2 := range gotO {
				if objDomain[o1] == objDomain[o2] && n1 > n2+1 && n2 < objSupply[o2] {
					t.Errorf("%s: objective %s got %d, %s got %d with questions left", e.ID, o1, n1, o2, n2)
				}
			}
		}
		// Second attempt: a question from the first set comes back only when
		// its objective had no unused question left.
		seen := map[string]int{}
		for _, id := range plan.QuestionIDs {
			seen[id] = 1
		}
		again := Build(lib, e, pool, rand.New(rand.NewPCG(11, 13)), seen)
		in := map[string]bool{}
		for _, id := range again.QuestionIDs {
			in[id] = true
		}
		for _, id := range again.QuestionIDs {
			if seen[id] == 0 {
				continue
			}
			_, o := topicOf(lib, byID[id])
			for _, q := range pool {
				if _, o2 := topicOf(lib, q); o2 == o && seen[q.ID] == 0 && !in[q.ID] {
					t.Errorf("%s: repeated %s while %s (same objective, unseen) was left out", e.ID, id, q.ID)
					break
				}
			}
		}
		if len(plan.QuestionIDs) > 3 && slices.Equal(plan.QuestionIDs, again.QuestionIDs) {
			t.Errorf("%s: two attempts got the same order", e.ID)
		}
	}
}

var simulationLibrary = sync.OnceValues(func() (*content.Library, error) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		return nil, err
	}
	return content.Load(root)
})

func loadLib(t *testing.T) *content.Library {
	t.Helper()
	lib, err := simulationLibrary()
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func TestBuildAndScore(t *testing.T) {
	lib := loadLib(t)
	e := lib.Exam("az-900")
	pool := lib.QuestionPool("az-900", true)
	if len(pool) == 0 {
		t.Skip("no AZ-900 questions")
	}
	plan := Build(lib, e, pool, rand.New(rand.NewPCG(1, 2)), nil)
	// A pool smaller than the exam size yields every question in a shorter
	// practice set; a big enough pool yields a full-length exam.
	size := e.SimQuestions()
	want, wantFull := len(pool), false
	if len(pool) >= size {
		want, wantFull = size, true
	}
	if len(plan.QuestionIDs) != want {
		t.Fatalf("want %d questions from a pool of %d, got %d", want, len(pool), len(plan.QuestionIDs))
	}
	if plan.Full != wantFull {
		t.Errorf("full = %v, want %v", plan.Full, wantFull)
	}
	seen := map[string]bool{}
	for _, id := range plan.QuestionIDs {
		if seen[id] {
			t.Fatalf("duplicate question %s", id)
		}
		seen[id] = true
	}
	if plan.Minutes < 5 || plan.Minutes > 45 {
		t.Errorf("unexpected plan: full=%v minutes=%d", plan.Full, plan.Minutes)
	}

	// All correct answers score 100 percent; no answers score zero.
	answers := map[string][]string{}
	for _, id := range plan.QuestionIDs {
		answers[id] = lib.Question(id, "en").Answer
	}
	correct, domains := Score(lib, e, plan.QuestionIDs, answers)
	if correct != len(plan.QuestionIDs) {
		t.Errorf("all-correct scored %d of %d", correct, len(plan.QuestionIDs))
	}
	sum := 0
	for _, d := range domains {
		sum += d.Total
	}
	if sum != len(plan.QuestionIDs) {
		t.Errorf("domain totals add up to %d, want %d", sum, len(plan.QuestionIDs))
	}
	if c, _ := Score(lib, e, plan.QuestionIDs, nil); c != 0 {
		t.Errorf("empty answers scored %d", c)
	}
}

func TestSignature(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	ids := []string{"q1", "q2"}
	sig := Sign(secret, "att", ids)
	if !Verify(secret, "att", ids, sig) {
		t.Fatal("valid signature rejected")
	}
	if Verify(secret, "att", []string{"q1", "q3"}, sig) || Verify(secret, "other", ids, sig) || Verify([]byte("x"), "att", ids, sig) {
		t.Fatal("tampered set accepted")
	}
}

// A domain with uneven objective sizes still supports disjoint attempts.
func TestCIPPEFreshSecondForm(t *testing.T) {
	lib := loadLib(t)
	exam := lib.Exam("cippe")
	pool := lib.QuestionPool("cippe", true)
	want := Allocate(exam.Domains, 90)
	for seed := uint64(1); seed <= 25; seed++ {
		rng := rand.New(rand.NewPCG(seed, 7))
		seen := map[string]int{}
		for form := 1; form <= 2; form++ {
			plan := Build(lib, exam, pool, rng, seen)
			domains := map[string]int{}
			topics := map[string]bool{}
			for _, id := range plan.QuestionIDs {
				if seen[id] > 0 || id == "cippe-q-0122" || id == "cippe-q-0123" {
					t.Fatalf("seed %d form %d drew repeated or replay-only item %s", seed, form, id)
				}
				seen[id]++
				domain, topic := topicOf(lib, lib.Question(id, "en"))
				domains[domain]++
				topics[topic] = true
			}
			if len(plan.QuestionIDs) != 90 || len(topics) != 18 || !maps.Equal(domains, want) {
				t.Fatalf("seed %d form %d: %d topics, domains %v, want %v", seed, form, len(topics), domains, want)
			}
		}
	}
}
