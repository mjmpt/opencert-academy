# Load test

How to run it: `sh app/loadtest.sh` on Linux (WSL or a spare VM, never production). It builds the app, starts it in public mode on port 8092 with `GOMAXPROCS=2` and a throwaway database, sends GET requests from 50 parallel clients for 20 seconds, and prints page sizes, latency and server memory. Change the load with `C=100 D=60s sh app/loadtest.sh`.

## Run of 2026-11-21

Machine: a developer laptop in WSL (Intel Core i9-13980HX), server limited to 2 CPUs. The load client ran on the same machine, so it took CPU from the server. A real 2 vCPU VM has slower cores, so expect roughly half the throughput there.

### Page sizes

The app sends uncompressed HTML; Caddy compresses it. The gzip column is what a visitor downloads.

| Page | Raw KB | Gzip KB |
|---|---|---|
| Catalog (en) | 4.7 | 1.7 |
| Catalog (pt-br) | 4.9 | 1.8 |
| Exam page AZ-900 | 12.8 | 3.5 |
| Lesson az900-l-1.1 | 6.1 | 2.5 |
| Lesson az900-l-2.3 (en) | 6.2 | 2.6 |
| Lesson az900-l-2.3 (pt-br) | 6.6 | 2.7 |
| Sign-in page | 2.6 | 1.2 |
| style.css (cached for a year) | 10.0 | 2.8 |

Budget in `plan.md`: a lesson page under 60 KB compressed. Actual: under 3 KB. A study session of 20 pages is about 60 KB of HTML plus one stylesheet, far below the 1.5 MB budget.

### Throughput and latency

- 221,089 requests in 20 seconds: about 11,000 requests per second.
- 0 errors, 0 responses with status 400 or higher.
- Latency: p50 4.4 ms, p95 10.4 ms, p99 12.4 ms, max 34 ms.
- Server memory: 38 MB at start, 56 MB at peak, 27 MB after the run.

For scale: 10,000 active users a month at 20 pages a day each is under 3 requests per second on average. Without Cloudflare caching, the origin still has more than 1,000 times that headroom.

### Sign-in cost

Sign-in is the expensive request. One argon2id check (m=19 MiB, t=2, p=1) takes 13.6 ms of CPU and allocates about 20 MB (`go test -bench=CheckPassword ./internal/auth/`). One core does about 70 sign-ins per second on this machine, so expect about 35 per core on a VM.

Memory was the real risk: 50 sign-ins at the same moment would need about 1 GB. Since 2026-11-21 the app runs at most `GOMAXPROCS` (at least 2) argon2id hashes at once and queues the rest, which caps that memory at about 40 MB on a 2 vCPU VM. Rate limits per IP and per account sit in front of that.

## Not covered yet

- Signed-in pages (simulation start, submit, result) under load. They add one SQLite write per start and per submit; WAL mode handles that, but it needs a measured run with a session cookie.
- A run on the real VM through Caddy and Cloudflare, once the VM exists.
