package content

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// Frozen list of previously deployed editions at fa92bf94e, excluding FOCP.
// Retire entries as the backlog is reviewed. New languages are new releases.
//
//go:embed legacy_editions.txt
var previouslyDeployed string

var legacyEditions = func() map[string]bool {
	m := map[string]bool{}
	for _, id := range strings.Fields(previouslyDeployed) {
		m[id] = true
	}
	return m
}()

func requiresReview(exam, lang string) bool { return !legacyEditions[exam+"/"+lang] }

var examPrediction = regexp.MustCompile(`(?i)\b(the exam (likes|cares|tends to|tests hardest|often|usually|expects|will ask|may describe)|exam (questions|writers) (often|like|lean|tend|usually)|questions (in this objective|here) (often|usually)|expect (questions|a question) (about|on|that))\b|試験(問題)?(が好む|に出ます|で最も|が最も|は.{0,12}傾向があります)`)

// CheckRelease is separate from draft validation so authors can check a work
// in progress without inventing approvals. Static export runs it before writing.
func (lib *Library) CheckRelease() []Problem {
	var out []Problem
	fail := func(path, msg string) { out = append(out, Problem{Path: path, Msg: msg}) }
	check := func(path, status string, r Review, body string) {
		if status == "retired" {
			return
		}
		if status != "published" {
			fail(path, "release needs status published after two independent reviews")
			return
		}
		a, b := strings.TrimSpace(r.Expert.By), strings.TrimSpace(r.Second.By)
		if a == "" || b == "" || strings.EqualFold(a, b) {
			fail(path, "record two distinct reviewers")
		}
		for _, v := range []Reviewer{r.Expert, r.Second} {
			if d, err := time.Parse(time.DateOnly, string(v.Date)); err != nil || d.After(time.Now().UTC().AddDate(0, 0, 1)) {
				fail(path, "review for "+v.By+" needs a valid review date (YYYY-MM-DD)")
			}
		}
		if string(r.Second.Date) < string(r.Expert.Date) {
			fail(path, "second review predates technical review")
		}
		if match := examPrediction.FindString(body); match != "" {
			fail(path, "unsupported exam prediction, teach the decision instead: "+match)
		}
	}
	type group struct {
		edition string
		choices int
	}
	positions := map[group][]int{}
	for _, in := range lib.introList {
		if requiresReview(in.Exam, in.Lang) {
			check(in.Path, in.Status, in.Review, string(in.HTML))
			if in.Lang == "en" {
				if e := lib.Exam(in.Exam); e != nil {
					for key, value := range map[string]Text{"questions": e.QuestionCount, "minutes": e.DurationMinutes, "pass": e.PassingScore} {
						v := strings.ToLower(strings.TrimSpace(string(value)))
						if (v == "" || strings.HasPrefix(v, "to confirm") || strings.HasPrefix(v, "not stated") || strings.HasPrefix(v, "not published")) && !e.Practice.IsEstimate(key) {
							fail(in.Path, "mark unconfirmed practice "+key+" in practice.estimated")
						}
					}
				}
			}
		}
	}
	for _, q := range lib.Questions {
		if requiresReview(q.Exam, q.Lang) {
			check(q.Path, q.Status, q.Review, questionText(q))
		}
	}
	for _, l := range lib.Lessons {
		if !requiresReview(l.Exam, l.Lang) {
			continue
		}
		check(l.Path, l.Status, l.Review, l.reviewText)
		if l.Lang != "en" {
			if en := lib.Lesson(l.Exam, l.ID, "en"); en != nil && !reflect.DeepEqual(branchKeys(en), branchKeys(l)) {
				fail(l.Path, "translated branch lab IDs, choices, verdicts and transitions must match English")
			}
		}
		for _, lab := range l.Labs {
			for id, node := range lab.branch {
				index := -1
				for i, c := range node.Choices {
					if c.Verdict == "best" {
						if index >= 0 {
							index = -2
							break
						}
						index = i
					}
				}
				n := len(node.Choices)
				if index < 0 || n < 2 {
					fail(l.Path, lab.ID+"/"+id+" needs at least two choices and exactly one best verdict")
					continue
				}
				k := group{l.Exam + "/" + l.Lang, n}
				if positions[k] == nil {
					positions[k] = make([]int, n)
				}
				positions[k][index]++
			}
		}
	}
	for k, counts := range positions {
		total := 0
		for _, n := range counts {
			total += n
		}
		if total < 3*k.choices {
			continue
		}
		for _, n := range counts {
			if n == 0 || 3*n > 2*total {
				fail(k.edition, fmt.Sprintf("vary best answers in %d-choice branch labs, position counts %v", k.choices, counts))
				break
			}
		}
	}
	return out
}

// Include stable identifiers, ordered verdicts and edges, never localized text.
func branchKeys(l *Lesson) map[string]map[string][][2]string {
	keys := map[string]map[string][][2]string{}
	for _, lab := range l.Labs {
		if lab.branch == nil {
			continue
		}
		nodes := map[string][][2]string{}
		for id, node := range lab.branch {
			for _, choice := range node.Choices {
				nodes[id] = append(nodes[id], [2]string{choice.Verdict, choice.Next})
			}
		}
		keys[lab.ID] = nodes
	}
	return keys
}

func questionText(q *Question) string {
	parts := []string{q.Scenario, q.Question, q.Explanation.Correct}
	for _, o := range q.Options {
		parts = append(parts, o.Text, q.Explanation.Wrong[o.ID])
	}
	return strings.Join(parts, "\n")
}

// CheckReleaseLinks restricts routine release scans to the editions covered by
// the gate. The weekly link job still checks the entire catalog.
func (lib *Library) CheckReleaseLinks(ctx context.Context, client *http.Client) []Problem {
	var selected Library
	for _, l := range lib.Lessons {
		if requiresReview(l.Exam, l.Lang) {
			selected.Lessons = append(selected.Lessons, l)
		}
	}
	for _, q := range lib.Questions {
		if requiresReview(q.Exam, q.Lang) {
			selected.Questions = append(selected.Questions, q)
		}
	}
	for _, i := range lib.introList {
		if requiresReview(i.Exam, i.Lang) {
			selected.introList = append(selected.introList, i)
		}
	}
	return selected.CheckLinks(ctx, client)
}

// Compare consecutive words, ignoring capitalization, markup and punctuation.
// This is a signal for editorial review, not a copyright determination.
var wordPattern = regexp.MustCompile(`[\pL\pN]+`)

func sourceWords(s string) []string { return wordPattern.FindAllString(strings.ToLower(s), -1) }

const overlapWords = 26

func sourcePassages(text string) map[string]bool {
	words := sourceWords(text)
	index := map[string]bool{}
	for i := overlapWords; i <= len(words); i++ {
		index[strings.Join(words[i-overlapWords:i], " ")] = true
	}
	return index
}
func copiedPassage(index map[string]bool, body string) string {
	words := sourceWords(body)
	for i := overlapWords; i <= len(words); i++ {
		if index[strings.Join(words[i-overlapWords:i], " ")] {
			return strings.Join(words[i-overlapWords:i-overlapWords+5], " ")
		}
	}
	return ""
}
