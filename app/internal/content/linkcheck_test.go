package content

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFetchPageInfoRetries429(t *testing.T) {
	old := retryWait
	retryWait = 10 * time.Millisecond
	defer func() { retryWait = old }()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte("<p>Hello Page</p>"))
	}))
	defer srv.Close()
	status, text, challenge, err := fetchPageInfo(context.Background(), srv.Client(), srv.URL)
	if err != nil || status != http.StatusOK || challenge || !strings.Contains(text, "hello page") {
		t.Fatalf("got status %d text %q challenge %v err %v", status, text, challenge, err)
	}
	if hits != 3 {
		t.Fatalf("want 3 requests, got %d", hits)
	}
}

func TestCheckLinksChallengeIsWarning(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("cf-mitigated", "challenge")
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	lib := &Library{Lessons: []*Lesson{{Path: "l.md", Sources: []Source{{URL: srv.URL}}}}}
	probs := lib.CheckLinks(context.Background(), srv.Client())
	if len(probs) != 1 || !probs[0].Warn || !strings.Contains(probs[0].String(), "warning:") {
		t.Fatalf("want one warning, got %+v", probs)
	}
}

func TestCheckLinksServerErrorIsWarning(t *testing.T) {
	old := retryWait
	retryWait = time.Millisecond
	defer func() { retryWait = old }()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	lib := &Library{Lessons: []*Lesson{{Path: "l.md", Sources: []Source{{URL: srv.URL}}}}}
	probs := lib.CheckLinks(context.Background(), srv.Client())
	if len(probs) != 1 || !probs[0].Warn {
		t.Fatalf("want one warning for 503, got %+v", probs)
	}
	if hits != 4 {
		t.Fatalf("want 4 attempts (1 + 3 retries), got %d", hits)
	}
}

func TestCheckLinks404StaysError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	lib := &Library{Lessons: []*Lesson{{Path: "l.md", Sources: []Source{{URL: srv.URL}}}}}
	probs := lib.CheckLinks(context.Background(), srv.Client())
	if len(probs) != 1 || probs[0].Warn {
		t.Fatalf("want one error for 404, got %+v", probs)
	}
}

func TestCheckLinksCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	lib := &Library{Lessons: []*Lesson{{Path: "lesson", Sources: []Source{{URL: "https://example.org/a"}, {URL: "https://example.org/b"}}}}}
	probs := lib.CheckLinks(ctx, http.DefaultClient)
	if len(probs) != 1 || probs[0].Warn || !strings.Contains(probs[0].Msg, "0 of 2") {
		t.Fatalf("expected one incomplete scan error: %+v", probs)
	}
}

func TestCheckLinksAccessBlocks(t *testing.T) {
	for _, tc := range []struct {
		body string
		warn bool
	}{
		{"Forbidden", false},
		{"The request could not be satisfied. Request blocked.", true},
		{"Access Denied You don't have permission to access this resource. https://errors.edgesuite.net/123", true},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(tc.body))
		}))
		src := []Source{{URL: srv.URL}}
		lib := &Library{Lessons: []*Lesson{{Path: "a", Sources: src}, {Path: "b", Sources: src}}}
		probs := lib.CheckLinks(context.Background(), srv.Client())
		srv.Close()
		want := 2
		if tc.warn {
			want = 1
		}
		if len(probs) != want || probs[0].Warn != tc.warn {
			t.Fatalf("%s: %+v", tc.body, probs)
		}
	}
}

type linkTestTransport func(*http.Request) (*http.Response, error)

func (f linkTestTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCheckLinksSalesforceHelpShell(t *testing.T) {
	const shell = "<title>Salesforce Help</title><p>Loading</p><p>× Sorry to interrupt</p><p>CSS Error</p><p>Refresh</p>"
	for _, tc := range []struct {
		name string
		url  string
		body string
		warn bool
	}{
		{"shell", "https://help.salesforce.com/s/articleView?id=topic", shell, true},
		{"actual article with missing phrase", "https://help.salesforce.com/s/articleView?id=topic", "<p>Other article content</p>", false},
		{"unrelated site with same text", "https://example.com/s/articleView?id=topic", shell, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: linkTestTransport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			lib := &Library{Lessons: []*Lesson{{Path: "lesson", Sources: []Source{{URL: tc.url, Expect: []string{"expected article phrase"}}}}}}
			problems := lib.CheckLinks(context.Background(), client)
			if len(problems) != 1 || problems[0].Warn != tc.warn {
				t.Fatalf("unexpected findings: %+v", problems)
			}
		})
	}
}

func TestCheckLinksServiceNow(t *testing.T) {
	var maps, topics atomic.Int32
	client := &http.Client{Transport: linkTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "www.servicenow.com" {
			t.Errorf("unexpected host %s", req.URL.Host)
		}
		var body string
		switch req.URL.Path {
		case "/docs/r/version/guide/a", "/docs/r/version/guide/b", "/docs/r/version/guide/missing":
			body = "Loading application... JavaScript required"
		case "/docs/api/khub/maps":
			maps.Add(1)
			body = `[{"id":"map1","metadata":[{"key":"ft:locale","values":["en-US"]},{"key":"ft:prettyUrl","values":["version/guide"]}]}]`
		case "/docs/api/khub/maps/map1/topics":
			topics.Add(1)
			body = `[{"readerUrl":"/r/version/guide/a","contentApiEndpoint":"/api/khub/maps/map1/topics/t1/content"},{"readerUrl":"/r/version/guide/b","contentApiEndpoint":"/api/khub/maps/map1/topics/t2/content"},{"readerUrl":"/r/version/guide/missing","contentApiEndpoint":"https://other.invalid/article"}]`
		case "/docs/api/khub/maps/map1/topics/t1/content", "/docs/api/khub/maps/map1/topics/t2/content":
			body = "<p>Real <b>article</b></p>"
		default:
			t.Errorf("unexpected URL %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	base := serviceNowDocs + "/r/version/guide/"
	lib := &Library{Lessons: []*Lesson{{Path: "lesson", Sources: []Source{
		{URL: base + "a", Expect: []string{"real article"}},
		{URL: base + "b", Expect: []string{"changed phrase"}},
		{URL: base + "missing"},
	}}}}
	probs := lib.CheckLinks(context.Background(), client)
	if len(probs) != 2 || maps.Load() != 1 || topics.Load() != 1 {
		t.Fatalf("got %+v, maps %d, topics %d", probs, maps.Load(), topics.Load())
	}
	for _, p := range probs {
		if p.Warn || !(strings.Contains(p.Msg, "/b does not contain") || strings.Contains(p.Msg, "/missing: reader path missing")) {
			t.Errorf("unexpected finding: %v", p)
		}
	}
}

func TestCheckLinksCancelledDuringFetch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &http.Client{Transport: linkTestTransport(func(req *http.Request) (*http.Response, error) {
		cancel()
		return nil, req.Context().Err()
	})}
	var sources []Source
	for i := range 50 {
		sources = append(sources, Source{URL: fmt.Sprintf("https://example.org/%d", i)})
	}
	lib := &Library{Lessons: []*Lesson{{Path: "lesson", Sources: sources}}}
	probs := lib.CheckLinks(ctx, client)
	if len(probs) != 1 || probs[0].Warn || !strings.Contains(probs[0].Msg, "0 of 50") {
		t.Fatalf("expected one cancellation error: %+v", probs)
	}
}

func TestCheckLinksDevNetHome(t *testing.T) {
	old := retryWait
	retryWait = time.Millisecond
	defer func() { retryWait = old }()
	const root = "https://developer.cisco.com/"
	const doc = root + "docs/catalyst-center/quickstart/"
	const home = `<link rel="canonical" href="https://developer.cisco.com/"><title>Cisco DevNet: APIs, SDKs</title>`
	const article = "<title>Quickstart</title><p>Device inventory</p>"
	for _, tc := range []struct {
		name, url, first, second string
		status, calls, problems  int
		warn                     bool
	}{
		{"article on retry", doc, home, article, 200, 2, 0, false},
		{"homepage twice", doc, home, home, 200, 2, 1, true},
		{"wrong article after retry", doc, home, "<p>Other content</p>", 200, 2, 2, false},
		{"not found on retry", doc, home, home, 404, 2, 2, false},
		{"missing phrase", doc, "<p>Other content</p>", "", 200, 1, 2, false},
		{"same title on an article", doc, strings.Replace(home, root, doc, 1), "", 200, 1, 2, false},
		{"requested homepage", root, home, "", 200, 1, 2, false},
		{"unrelated domain", "https://example.com/docs/", home, "", 200, 1, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			client := &http.Client{Transport: linkTestTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != tc.url {
					t.Errorf("unexpected retry URL %s", req.URL)
				}
				body, status := tc.first, http.StatusOK
				if calls.Add(1) > 1 {
					body, status = tc.second, tc.status
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			src := []Source{{URL: tc.url, Expect: []string{"device inventory"}}}
			lib := &Library{Lessons: []*Lesson{{Path: "en", Sources: src}, {Path: "ja", Sources: src}}}
			got := lib.CheckLinks(context.Background(), client)
			if int(calls.Load()) != tc.calls || len(got) != tc.problems {
				t.Fatalf("got %d requests, findings %+v", calls.Load(), got)
			}
			for _, p := range got {
				if p.Warn != tc.warn || (p.Warn && !strings.Contains(p.Msg, "references: 2")) {
					t.Errorf("unexpected finding %+v", p)
				}
			}
		})
	}
}

func TestAcceptedSource(t *testing.T) {
	old := retryWait
	retryWait = time.Millisecond
	defer func() { retryWait = old }()
	const gdpr = "https://eur-lex.europa.eu/eli/reg/2016/679/oj"
	for _, tc := range []struct {
		name, url             string
		primary, mirror       int
		body                  string
		wantHits, wantMirrors int
		failure               string
	}{
		{"transient", gdpr, 200, 0, "actual provision", 2, 0, ""},
		{"persistent", "https://example.org/law", 202, 0, "actual provision", 4, 0, "answered 202"},
		{"exact edition", gdpr, 202, 200, "actual provision", 4, 1, ""},
		{"wrong edition", gdpr, 202, 200, "other text", 4, 1, "does not contain"},
		{"unavailable edition", gdpr, 202, 503, "actual provision", 4, 4, "EU Publications Office"},
		{"missing primary", gdpr, 404, 0, "actual provision", 2, 0, "answered 404"},
		{"primary changed", gdpr, 200, 0, "other text", 2, 0, "does not contain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hits, mirrors int
			client := &http.Client{Transport: linkTestTransport(func(req *http.Request) (*http.Response, error) {
				code := tc.primary
				switch req.URL.String() {
				case tc.url:
					hits++
					if hits == 1 {
						code = http.StatusAccepted
					}
				case "https://publications.europa.eu/resource/cellar/3e485e15-11bd-11e6-ba9a-01aa75ed71a1.0006.03/DOC_1":
					mirrors++
					code = tc.mirror
				default:
					return nil, fmt.Errorf("unexpected request %s", req.URL)
				}
				return &http.Response{StatusCode: code, Header: http.Header{"Retry-After": {"0"}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			lib := &Library{Lessons: []*Lesson{
				{Path: "a", Sources: []Source{{URL: tc.url, Expect: []string{"actual provision"}}}},
				{Path: "b", Sources: []Source{{URL: tc.url}}},
			}}
			problems := lib.CheckLinks(context.Background(), client)
			if hits != tc.wantHits || mirrors != tc.wantMirrors {
				t.Fatalf("requests %d, mirror requests %d", hits, mirrors)
			}
			if tc.failure == "" {
				if len(problems) != 0 {
					t.Fatal(problems)
				}
			} else if len(problems) == 0 || problems[0].Warn || !strings.Contains(problems[0].Msg, tc.failure) {
				t.Fatal(problems)
			}
			if tc.primary == 202 && tc.mirror != 200 && (len(problems) != 1 || !strings.Contains(problems[0].Msg, "references: 2")) {
				t.Fatal(problems)
			}
		})
	}
}

func TestAcceptedSourceCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	client := &http.Client{Transport: linkTestTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		cancel()
		return &http.Response{StatusCode: http.StatusAccepted, Header: http.Header{"Retry-After": {"60"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	status, _, _, err := fetchPageInfo(ctx, client, "https://eur-lex.europa.eu/eli/reg/2016/679/oj")
	if status != http.StatusAccepted || err != context.Canceled || calls != 1 {
		t.Fatalf("got status %d, error %v, %d calls", status, err, calls)
	}
}
