package content

import (
	"context"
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
