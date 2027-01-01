// Package sim builds practice simulations that follow an exam's domain weights
// and scores them.
package sim

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"math/rand/v2"
	"sort"
	"strings"

	"opencertacademy.com/oca/internal/content"
)

// DefaultSize is used when the vendor does not state a question count.
const DefaultSize = 50

// Plan describes one simulation before it starts.
type Plan struct {
	QuestionIDs []string
	Minutes     int
	Full        bool // true when the pool was big enough for a full-length exam
}

// Build picks questions for exam from pool. Learning mode and exam mode both
// use it.
//
// Balance: each domain gets a share of the set in proportion to the vendor's
// published weight (largest remainder method; domains without a published
// weight share evenly). Inside a domain the questions are spread evenly across
// its objectives, taken in turn, so one well-stocked objective cannot crowd out
// the others. If a domain holds fewer questions than its share, the gap goes to
// the other domains, again in proportion to their weights.
//
// Freshness: seen counts how often the user already got each question in
// recent attempts (nil is fine). Prefer a wholly fresh domain when it can
// cover every objective. Otherwise rank by freshness within each objective.
//
// Order: the final set is shuffled, so domains and topics are mixed and no
// question keeps a fixed position between attempts.
func Build(lib *content.Library, exam *content.Exam, pool []*content.Question, rng *rand.Rand, seen map[string]int) Plan {
	size := exam.SimQuestions()
	base := size
	minutes := exam.SimMinutes()
	full := len(pool) >= size
	if !full {
		size = len(pool)
	}

	// domain ID -> objective ID -> questions
	groups := map[string]map[string][]*content.Question{}
	supply := map[string]int{}
	for _, q := range pool {
		d, obj := "", ""
		if len(q.ObjectiveIDs) > 0 {
			d = lib.DomainOf(q.ObjectiveIDs[0])
			obj = lib.ObjectiveOf(q.ObjectiveIDs[0])
			if obj == "" {
				obj = q.ObjectiveIDs[0]
			}
		}
		if groups[d] == nil {
			groups[d] = map[string][]*content.Question{}
		}
		groups[d][obj] = append(groups[d][obj], q)
		supply[d]++
	}

	var picked []string
	used := map[string]bool{}
	// takeDomain takes n questions from domain d, one objective at a time.
	takeDomain := func(d string, n int) {
		queues := freshQueues(groups[d], rng, seen)
		// Different objective sizes and integer quotas can force repeats even
		// with a full second form available. Keep the same domain allocation.
		if len(seen) > 0 {
			fresh := make([][]*content.Question, len(queues))
			total := 0
			for i, queue := range queues {
				for _, q := range queue {
					if seen[q.ID] == 0 && !used[q.ID] {
						fresh[i] = append(fresh[i], q)
					}
				}
				if len(fresh[i]) == 0 {
					total = 0
					break
				}
				total += len(fresh[i])
			}
			if total >= n {
				queues = fresh
			}
		}
		for n > 0 {
			progress := false
			for i := range queues {
				if n == 0 {
					break
				}
				for len(queues[i]) > 0 && used[queues[i][0].ID] {
					queues[i] = queues[i][1:]
				}
				if len(queues[i]) == 0 {
					continue
				}
				q := queues[i][0]
				queues[i] = queues[i][1:]
				used[q.ID] = true
				picked = append(picked, q.ID)
				n--
				progress = true
			}
			if !progress {
				return
			}
		}
	}

	quota := AllocateCapped(exam.Domains, size, supply)
	for _, d := range exam.Domains {
		takeDomain(d.ID, quota[d.ID])
	}
	// Questions whose objective is not in the exam outline only fill a gap
	// that the outline's domains could not.
	if len(picked) < size {
		takeDomain("", size-len(picked))
	}
	if len(picked) < size {
		rest := make([]string, 0, len(groups))
		for d := range groups {
			rest = append(rest, d)
		}
		sort.Strings(rest)
		for _, d := range rest {
			takeDomain(d, size-len(picked))
		}
	}
	rng.Shuffle(len(picked), func(i, j int) { picked[i], picked[j] = picked[j], picked[i] })

	if !full {
		// A shorter practice set gets the same time per question as the real exam.
		minutes = int(math.Ceil(float64(minutes) * float64(len(picked)) / float64(base)))
		if minutes < 5 {
			minutes = 5
		}
	}
	return Plan{QuestionIDs: picked, Minutes: minutes, Full: full}
}

// freshQueues returns one queue per objective, in random objective order.
// Inside a queue the questions the user has seen least come first; ties are in
// random order.
func freshQueues(byObj map[string][]*content.Question, rng *rand.Rand, seen map[string]int) [][]*content.Question {
	keys := make([]string, 0, len(byObj))
	for k := range byObj {
		keys = append(keys, k)
	}
	sort.Strings(keys) // fixed start so the rng alone decides the order
	rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	out := make([][]*content.Question, 0, len(keys))
	for _, k := range keys {
		qs := append([]*content.Question(nil), byObj[k]...)
		rng.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
		sort.SliceStable(qs, func(a, b int) bool { return seen[qs[a].ID] < seen[qs[b].ID] })
		out = append(out, qs)
	}
	return out
}

// AllocateCapped splits size questions across domains by weight, but never
// gives a domain more than supply[domain] questions. What a short domain cannot
// take is shared among the others by weight. The result can add up to less
// than size only when the domains together hold fewer questions.
func AllocateCapped(domains []content.Domain, size int, supply map[string]int) map[string]int {
	out := map[string]int{}
	var active []content.Domain
	for _, d := range domains {
		if supply[d.ID] > 0 {
			active = append(active, d)
		}
	}
	left := size
	for len(active) > 0 && left > 0 {
		alloc := Allocate(active, left)
		var keep []content.Domain
		for _, d := range active {
			if alloc[d.ID] >= supply[d.ID] {
				out[d.ID] = supply[d.ID]
				left -= supply[d.ID]
			} else {
				keep = append(keep, d)
			}
		}
		if len(keep) == len(active) {
			for _, d := range active {
				out[d.ID] = alloc[d.ID]
			}
			return out
		}
		active = keep
	}
	return out
}

// Allocate splits size questions across domains by weight.
func Allocate(domains []content.Domain, size int) map[string]int {
	out := map[string]int{}
	if len(domains) == 0 || size == 0 {
		return out
	}
	weights := make([]float64, len(domains))
	total := 0.0
	for i, d := range domains {
		weights[i] = d.WeightValue()
		total += weights[i]
	}
	if total == 0 {
		for i := range weights {
			weights[i] = 1
		}
		total = float64(len(weights))
	}
	type rem struct {
		i int
		r float64
	}
	var rems []rem
	given := 0
	for i, d := range domains {
		exact := float64(size) * weights[i] / total
		n := int(math.Floor(exact))
		out[d.ID] = n
		given += n
		rems = append(rems, rem{i, exact - float64(n)})
	}
	sort.SliceStable(rems, func(a, b int) bool { return rems[a].r > rems[b].r })
	for k := 0; given < size; k++ {
		out[domains[rems[k%len(rems)].i].ID]++
		given++
	}
	return out
}

// DomainScore is the result for one exam domain.
type DomainScore struct {
	DomainID string `json:"domain"`
	Name     string `json:"name"`
	Correct  int    `json:"correct"`
	Total    int    `json:"total"`
}

func (d DomainScore) Percent() int {
	if d.Total == 0 {
		return 0
	}
	return int(math.Round(100 * float64(d.Correct) / float64(d.Total)))
}

// Score marks answers. answers maps question ID to picked option IDs.
func Score(lib *content.Library, exam *content.Exam, ids []string, answers map[string][]string) (correct int, domains []DomainScore) {
	idx := map[string]int{}
	for _, d := range exam.Domains {
		idx[d.ID] = len(domains)
		domains = append(domains, DomainScore{DomainID: d.ID, Name: d.Name})
	}
	for _, id := range ids {
		q := lib.Question(id, "en")
		if q == nil {
			continue
		}
		ok := q.IsCorrect(answers[id])
		if ok {
			correct++
		}
		if len(q.ObjectiveIDs) == 0 {
			continue
		}
		if i, found := idx[lib.DomainOf(q.ObjectiveIDs[0])]; found {
			domains[i].Total++
			if ok {
				domains[i].Correct++
			}
		}
	}
	return correct, domains
}

// Scaled is a result expressed on the vendor's own scale.
type Scaled struct {
	Score    int  // estimated score on the vendor scale
	Min, Max int  // the scale
	Pass     int  // passing mark on the same scale
	Target   int  // suggested safety target for practice
	Percent  bool // the vendor reports a percentage
	Passed   bool
	PassEst  bool // the passing mark is our estimate (vendor does not publish it)
}

// ScaleResult maps correct answers out of total onto the exam's score scale.
// Vendors scale and weight items, so this linear mapping is an estimate; the
// result page says so. Target sits halfway between the passing mark and the
// top of the scale (700 of 1000 gives 850, 750 of 900 gives 825, 67% gives
// 84%), a margin that absorbs a harder exam form or a bad day.
func ScaleResult(e *content.Exam, correct, total int) Scaled {
	lo, hi, pass, pct := e.Scale()
	r := Scaled{Min: lo, Max: hi, Pass: pass, Percent: pct, PassEst: e.Practice.IsEstimate("pass") || (pct && e.Practice.Pass == 0)}
	frac := 0.0
	if total > 0 {
		frac = float64(correct) / float64(total)
	}
	r.Score = int(math.Round(float64(lo) + frac*float64(hi-lo)))
	r.Passed = r.Score >= pass
	t := float64(pass) + float64(hi-pass)/2
	if hi-lo >= 200 {
		r.Target = int(math.Round(t/10) * 10) // round to tens on point scales
	} else {
		r.Target = int(math.Round(t))
	}
	return r
}

// Sign returns an HMAC over the attempt ID and its question set, so a submitted
// form cannot swap in other questions.
func Sign(secret []byte, attemptID string, ids []string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(attemptID))
	m.Write([]byte{0})
	m.Write([]byte(strings.Join(ids, ",")))
	return hex.EncodeToString(m.Sum(nil))
}

// Verify checks a signature made by Sign.
func Verify(secret []byte, attemptID string, ids []string, sig string) bool {
	want := Sign(secret, attemptID, ids)
	return hmac.Equal([]byte(want), []byte(sig))
}
