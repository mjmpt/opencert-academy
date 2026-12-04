// srccheck reads lines "url | phrase | phrase" from stdin, fetches each URL and
// reports status and missing phrases, with the same normalization as oca.
package main

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	reScript = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	reTag    = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpace  = regexp.MustCompile(`\s+`)
)

func normalize(s string) string {
	s = html.UnescapeString(s)
	s = strings.NewReplacer(" ", " ", "’", "'", "‘", "'", "“", `"`, "”", `"`).Replace(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(strings.ToLower(s), " "))
}

func main() {
	c := &http.Client{Timeout: 25 * time.Second}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var lines []string
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l != "" && !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	out := make([]string, len(lines))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, l := range lines {
		wg.Add(1)
		go func(i int, l string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			parts := strings.Split(l, "|")
			u := strings.TrimSpace(parts[0])
			req, _ := http.NewRequest("GET", u, nil)
			req.Header.Set("User-Agent", "OpenCertAcademy-linkcheck/1.0")
			resp, err := c.Do(req)
			if err != nil {
				out[i] = "ERR  " + u + " " + err.Error()
				return
			}
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
			resp.Body.Close()
			t := normalize(reTag.ReplaceAllString(reScript.ReplaceAllString(string(b), " "), " "))
			var miss []string
			for _, p := range parts[1:] {
				p = strings.TrimSpace(p)
				if p != "" && !strings.Contains(t, normalize(p)) {
					miss = append(miss, p)
				}
			}
			if os.Getenv("DUMP") != "" {
				n := len(t)
				if n > 2500 {
					n = 2500
				}
				fmt.Fprintf(os.Stderr, "\n#### %s\n%s\n", u, t[:n])
			}
			tag := "OK  "
			if resp.StatusCode != 200 || len(miss) > 0 {
				tag = "BAD "
			}
			out[i] = fmt.Sprintf("%s %d %s missing=%q len=%d", tag, resp.StatusCode, u, miss, len(t))
		}(i, l)
	}
	wg.Wait()
	for _, o := range out {
		fmt.Println(o)
	}
}
