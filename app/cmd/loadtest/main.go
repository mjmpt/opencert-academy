// Command loadtest sends GET requests to a running OpenCert Academy server and
// reports throughput, latency percentiles and page sizes (raw and gzip), to
// compare with the traffic budget in docs/load-test.md.
//
//	go run ./cmd/loadtest -base http://127.0.0.1:8092 -c 50 -d 20s /en/ /en/exams/az-900/
//
// Only use it against your own servers.
package main

import (
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	base := flag.String("base", "http://127.0.0.1:8092", "server origin")
	conc := flag.Int("c", 50, "concurrent clients")
	dur := flag.Duration("d", 20*time.Second, "test duration")
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "give at least one path")
		os.Exit(2)
	}

	client := &http.Client{
		Timeout:       10 * time.Second,
		Transport:     &http.Transport{MaxIdleConnsPerHost: *conc, MaxConnsPerHost: *conc},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	fmt.Printf("%-48s %8s %8s %6s\n", "page", "raw KB", "gzip KB", "status")
	for _, p := range paths {
		resp, err := client.Get(*base + p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var gz bytes.Buffer
		w, _ := gzip.NewWriterLevel(&gz, gzip.DefaultCompression)
		w.Write(body)
		w.Close()
		fmt.Printf("%-48s %8.1f %8.1f %6d\n", p, float64(len(body))/1024, float64(gz.Len())/1024, resp.StatusCode)
	}

	var (
		mu    sync.Mutex
		lat   []time.Duration
		errs  atomic.Int64
		bad   atomic.Int64
		total atomic.Int64
		wg    sync.WaitGroup
	)
	stop := time.Now().Add(*dur)
	for i := 0; i < *conc; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var local []time.Duration
			for n := i; time.Now().Before(stop); n++ {
				t0 := time.Now()
				resp, err := client.Get(*base + paths[n%len(paths)])
				if err != nil {
					errs.Add(1)
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode >= 400 {
					bad.Add(1)
				}
				local = append(local, time.Since(t0))
				total.Add(1)
			}
			mu.Lock()
			lat = append(lat, local...)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	sort.Slice(lat, func(a, b int) bool { return lat[a] < lat[b] })
	pct := func(q float64) time.Duration {
		if len(lat) == 0 {
			return 0
		}
		return lat[int(q*float64(len(lat)-1))]
	}
	fmt.Printf("\n%d clients for %s: %d requests, %.0f req/s, %d errors, %d status >= 400\n",
		*conc, *dur, total.Load(), float64(total.Load())/dur.Seconds(), errs.Load(), bad.Load())
	fmt.Printf("latency p50 %s  p95 %s  p99 %s  max %s\n",
		pct(.50).Round(time.Microsecond), pct(.95).Round(time.Microsecond), pct(.99).Round(time.Microsecond), pct(1).Round(time.Microsecond))
}
