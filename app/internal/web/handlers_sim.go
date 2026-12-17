package web

import (
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"opencertacademy.com/oca/internal/content"
	"opencertacademy.com/oca/internal/sim"
	"opencertacademy.com/oca/internal/store"
)

const (
	maxAttemptsPerDay = 20
	learnMinutes      = 24 * 60 // learning mode: untimed in practice
	recentAttempts    = 10      // attempts that count as "recently seen" for question rotation
)

func (s *Server) simStart(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	e := s.lib.Exam(r.PathValue("exam"))
	if e == nil {
		s.notFound(w, r)
		return
	}
	if !s.allow(w, r, "sim-start:"+strconv.FormatInt(u.ID, 10), 10, 10*time.Minute) {
		return
	}
	n, err := s.st.CountAttemptsSince(ctx, u.ID, time.Now().Add(-24*time.Hour))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if n >= maxAttemptsPerDay {
		s.message(w, r, http.StatusTooManyRequests, "error.title", "error.rate")
		return
	}
	pool := s.lib.QuestionPool(e.ID, s.cfg.AllowDrafts)
	if len(pool) == 0 {
		s.message(w, r, http.StatusConflict, "exam.practice", "exam.empty_pool")
		return
	}
	// Question selection draws from a ChaCha8 stream seeded by crypto/rand, so
	// the next set cannot be predicted from earlier ones.
	var seed [32]byte
	if _, err := crand.Read(seed[:]); err != nil {
		s.serverError(w, r, err)
		return
	}
	// Questions from the user's recent attempts go to the back of each queue,
	// so a new attempt brings questions the user has not met yet.
	seen, err := s.st.RecentQuestions(ctx, u.ID, e.ID, recentAttempts)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	plan := sim.Build(s.lib, e, pool, rand.New(rand.NewChaCha8(seed)), seen) // #nosec G404 -- ChaCha8 seeded from crypto/rand
	// Learning mode shows each answer and explanation on request and has no
	// time limit (the deadline only closes an abandoned attempt after a day).
	mode, minutes := store.ModeExam, plan.Minutes
	if r.PostFormValue("mode") == store.ModeLearn {
		mode, minutes = store.ModeLearn, learnMinutes
	}
	a, err := s.st.CreateAttempt(ctx, u.ID, e.ID, langFrom(r), plan.QuestionIDs, minutes, mode)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/"+langFrom(r)+"/sim/"+a.ID+"/", http.StatusSeeOther)
}

// loadAttempt returns the attempt if it belongs to the signed-in user. Any
// other case answers 404, so attempt IDs of other users cannot be probed.
func (s *Server) loadAttempt(w http.ResponseWriter, r *http.Request) (*store.Attempt, *content.Exam, bool) {
	a, err := s.st.Attempt(r.Context(), userFrom(r).ID, r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		s.notFound(w, r)
		return nil, nil, false
	} else if err != nil {
		s.serverError(w, r, err)
		return nil, nil, false
	}
	e := s.lib.Exam(a.Exam)
	if e == nil {
		s.notFound(w, r)
		return nil, nil, false
	}
	return a, e, true
}

type simItem struct {
	N       int
	Q       *content.Question
	Options []content.Option
	Picks   int
}

// shuffledOptions orders options the same way every time for one attempt, and
// differently between attempts, so position is never a clue.
func shuffledOptions(attemptID string, q *content.Question) []content.Option {
	opts := append([]content.Option(nil), q.Options...)
	sum := sha256.Sum256([]byte(attemptID + "|" + q.ID))
	// #nosec G404 -- deterministic on purpose: the same attempt must show the same order on reload.
	rng := rand.New(rand.NewPCG(binary.LittleEndian.Uint64(sum[:8]), binary.LittleEndian.Uint64(sum[8:16])))
	rng.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	return opts
}

func (s *Server) simPage(w http.ResponseWriter, r *http.Request) {
	a, e, ok := s.loadAttempt(w, r)
	if !ok {
		return
	}
	if a.Finished() {
		http.Redirect(w, r, "/"+langFrom(r)+"/sim/"+a.ID+"/result/", http.StatusSeeOther)
		return
	}
	lang := langFrom(r)
	var items []simItem
	for i, id := range a.QuestionIDs {
		q := s.lib.Question(id, lang)
		if q == nil {
			continue
		}
		items = append(items, simItem{N: i + 1, Q: q, Options: shuffledOptions(a.ID, q), Picks: len(q.Answer)})
	}
	p := s.page(r, "sim.title")
	p.D["exam"] = e
	p.D["attempt"] = a
	p.D["items"] = items
	p.D["total"] = len(a.QuestionIDs)
	p.D["minutes"] = int(a.DeadlineAt.Sub(a.StartedAt).Minutes())
	p.D["sig"] = sim.Sign(s.cfg.Secret, a.ID, a.QuestionIDs)
	p.D["drafts"] = s.cfg.AllowDrafts
	p.D["learn"] = a.Learning()
	s.render(w, http.StatusOK, "sim", p)
}

func (s *Server) simSubmit(w http.ResponseWriter, r *http.Request) {
	a, e, ok := s.loadAttempt(w, r)
	if !ok {
		return
	}
	lang := langFrom(r)
	result := "/" + lang + "/sim/" + a.ID + "/result/"
	if a.Finished() {
		http.Redirect(w, r, result, http.StatusSeeOther)
		return
	}
	if !sim.Verify(s.cfg.Secret, a.ID, a.QuestionIDs, r.PostFormValue("sig")) {
		s.message(w, r, http.StatusBadRequest, "error.title", "error.csrf")
		return
	}
	answers := map[string][]string{}
	for _, id := range a.QuestionIDs {
		q := s.lib.Question(id, "en")
		if q == nil {
			continue
		}
		valid := map[string]bool{}
		for _, o := range q.Options {
			valid[o.ID] = true
		}
		var picked []string
		seen := map[string]bool{}
		for _, v := range r.PostForm["q_"+id] {
			if valid[v] && !seen[v] {
				seen[v] = true
				picked = append(picked, v)
			}
		}
		if !q.Multi() && len(picked) > 1 {
			picked = picked[:1]
		}
		// A typed answer: app.js ticks the matching (hidden) option while
		// the learner types; without JavaScript, or for an accepted spelling
		// that is not an option text, the server matches the text itself.
		if q.Fill() && len(picked) == 0 {
			if v := r.PostFormValue("t_" + id); len(v) <= 200 {
				if m := q.MatchFill(v); m != "" {
					picked = []string{m}
				}
			}
		}
		if len(picked) > 0 {
			answers[id] = picked
		}
	}
	correct, domains := sim.Score(s.lib, e, a.QuestionIDs, answers)
	if err := s.st.FinishAttempt(r.Context(), a.UserID, a.ID, answers, correct, domains); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, result, http.StatusSeeOther)
}

type resultItem struct {
	N       int
	Q       *content.Question
	Picked  []string
	Correct bool
}

func (s *Server) simResult(w http.ResponseWriter, r *http.Request) {
	a, e, ok := s.loadAttempt(w, r)
	if !ok {
		return
	}
	lang := langFrom(r)
	if !a.Finished() {
		http.Redirect(w, r, "/"+lang+"/sim/"+a.ID+"/", http.StatusSeeOther)
		return
	}
	var domains []sim.DomainScore
	json.Unmarshal(a.DomainScores, &domains)
	for i, d := range domains {
		domains[i].Name = s.lib.DomainName(e.ID, lang, d.DomainID, d.Name)
	}
	var items []resultItem
	for i, id := range a.QuestionIDs {
		q := s.lib.Question(id, lang)
		base := s.lib.Question(id, "en")
		if q == nil || base == nil {
			continue
		}
		items = append(items, resultItem{N: i + 1, Q: q, Picked: a.Answers[id], Correct: base.IsCorrect(a.Answers[id])})
	}
	p := s.page(r, "result.title")
	p.D["exam"] = e
	p.D["attempt"] = a
	p.D["items"] = items
	p.D["domains"] = domains
	p.D["total"] = len(a.QuestionIDs)
	p.D["late"] = !a.Learning() && a.FinishedAt.After(a.DeadlineAt.Add(30*time.Second))
	p.D["reported"] = r.URL.Query().Get("reported")
	p.D["scaled"] = sim.ScaleResult(e, a.Correct, len(a.QuestionIDs))
	p.D["learn"] = a.Learning()
	wrong := 0
	for _, it := range items {
		if !it.Correct {
			wrong++
		}
	}
	p.D["wrong"] = wrong
	s.render(w, http.StatusOK, "result", p)
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if !s.allow(w, r, "report:"+s.clientKey(r), 10, time.Hour) {
		return
	}
	item := strings.TrimSpace(r.PostFormValue("item"))
	msg := strings.TrimSpace(r.PostFormValue("message"))
	if s.lib.Question(item, "en") == nil || msg == "" {
		s.message(w, r, http.StatusBadRequest, "error.title", "error.not_found")
		return
	}
	if utf8.RuneCountInString(msg) > 2000 {
		msg = string([]rune(msg)[:2000])
	}
	if err := s.st.AddReport(r.Context(), item, langFrom(r), u.ID, msg); err != nil {
		s.serverError(w, r, err)
		return
	}
	back := localPath(r.PostFormValue("next"))
	sep := "?"
	if strings.Contains(back, "?") {
		sep = "&"
	}
	http.Redirect(w, r, back+sep+"reported="+item+"#"+item, http.StatusSeeOther)
}
