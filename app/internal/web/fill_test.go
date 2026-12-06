package web

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// Typed answers ("fill" items): the page shows a text box with the options as
// an autocomplete list, never the answer, and the server scores the typed
// text without JavaScript (no option ticked).
func TestTypedAnswerScoring(t *testing.T) {
	e := newEnv(t, true)
	ana := e.client()
	ana.signupAndVerify("ana@example.com", "correct horse battery staple 9")
	ana.login("ana@example.com", "correct horse battery staple 9")

	resp, page := ana.post("/en/exams/pcep/", "/en/exams/pcep/simulations/", nil)
	if resp.StatusCode != 200 || !strings.Contains(resp.Request.URL.Path, "/sim/") {
		t.Skipf("no pcep simulation (course missing?): %d %s", resp.StatusCode, resp.Request.URL.Path)
	}
	simPath := resp.Request.URL.Path
	fills := regexp.MustCompile(`name="t_(pcep-q-\d{4})"`).FindAllStringSubmatch(page, -1)
	if len(fills) < 2 {
		t.Fatalf("want typed-answer items in the pcep simulation, got %d", len(fills))
	}
	if !strings.Contains(page, `<datalist id="dl_`+fills[0][1]+`">`) {
		t.Error("typed item has no autocomplete list")
	}
	if strings.Contains(page, "data-acc") || strings.Contains(page, `class="opt right"`) {
		t.Error("exam mode must not reveal the answer of typed items")
	}
	sig := regexp.MustCompile(`name="sig" value="([0-9a-f]+)"`).FindStringSubmatch(page)
	vals := url.Values{"sig": {sig[1]}}
	// First typed item: the right text with extra spaces. Second: wrong text.
	q0 := e.lib.Question(fills[0][1], "en")
	right := ""
	for _, o := range q0.Options {
		if o.ID == q0.Answer[0] {
			right = o.Text
		}
	}
	vals.Set("t_"+fills[0][1], "  "+right+"  ")
	vals.Set("t_"+fills[1][1], "certainly not an option")
	resp, body := ana.post(simPath, simPath, vals)
	if !strings.HasSuffix(resp.Request.URL.Path, "/result/") {
		t.Fatalf("submit: %d %s", resp.StatusCode, resp.Request.URL.Path)
	}
	if !strings.Contains(body, "1 of ") {
		t.Errorf("want exactly 1 correct (the typed right answer), result page: %s", regexp.MustCompile(`\d+ of \d+ correct`).FindString(body))
	}
	a := regexp.MustCompile(`(?s)<article class="q review right" id="` + fills[0][1] + `"`).MatchString(body)
	if !a {
		t.Error("typed right answer not scored right")
	}
}
