---
id: redis-l-014
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-2.2
lang: en
title: Suppress concurrent cache misses for hot query results
summary: Protect a costly aggregate query from a cache stampede with bounded single-flight coordination and a deliberate
  failure path.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/use-cases/cache-aside/redis-py/
  title: Redis cache-aside with redis-py (Redis)
  checked: '2026-12-13'
  expect:
  - When a popular key expires, every concurrent reader observes the miss at the same instant
  - short-lived lock
- url: https://redis.io/docs/latest/develop/clients/error-handling/
  title: Error handling (Redis)
  checked: '2026-12-13'
  expect:
  - Cache reads (fallback to database)
  - Cache writes (data loss is acceptable)
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A ticketing service calculates a costly availability summary for the current event. The summary is cached for one minute, but when it expires, a burst of requests all miss together and overloads the source database. The Python team needs a coordination pattern that lets one request rebuild the value, keeps waiting bounded, and still serves a correct result if Redis cannot be reached.
:::

## What you need to know

### Why a stampede happens

A cache stampede occurs when multiple requests for the same popular key miss close together and independently run the expensive loader. Expiration can synchronize the misses, especially when many application workers observe one hot key. The cache has reduced ordinary load, but the expiration event shifts that load back to the primary at the moment traffic is already high.

A lock can coordinate loaders. A caller attempts to create a lock key only if it does not exist, using `SET` with `NX` and an expiration. The successful caller loads the primary and writes the result. Other callers wait briefly for the cache to be populated, rather than immediately issuing the same query. In Redis’s redis-py cache-aside guide, a Lua-backed single-flight lock is used for this coordination. Lua can make a group of Redis operations atomic from the server’s point of view, which matters when lock ownership and release must be checked together.

The lock is not the cached data and should never be treated as a durable job record. It needs a short expiry so a process crash does not leave the key blocking work indefinitely. The expiry must exceed the expected loader duration with some margin. If the loader can run longer than the lock lifetime, a second caller may acquire the expired lock and duplicate the query. Measure real loader duration and set a bound. Do not use an unbounded lock.

### Ownership and safe release

A lock value should be a unique token generated for that acquisition attempt. On release, delete the lock only if its current value still matches that token. Otherwise, a slow original loader could delete a newer lock acquired after the original lock expired. The compare-and-delete check must be atomic, commonly through a small Lua script. A separate `GET` followed by `DEL` is racy because another client can replace the key between those commands.

Lock acquisition alone does not ensure the result is fresh. The loader still needs a defined cache write policy and expiry, and invalidation still needs to happen after authoritative changes. The lock only reduces duplicate work among callers using the same coordination key. Ensure the lock key and cache key are derived from the same canonical query identity, but use distinct prefixes so their purposes are clear.

### Waiting, fallback, and overload

A waiting caller should poll for the cache entry only for a bounded period. It can stop when the result appears, when a request deadline is near, or when the lock expires. If the wait ends without a result, decide whether to make one primary request, return a controlled service response, or serve a previously acceptable stale value. An unbounded loop merely moves the stampede into waiting threads and can exhaust the application’s worker pool.

Redis failure has different consequences for a read and a cache write. Redis documentation describes graceful degradation for cache reads by falling back to the database, and a log-and-continue approach for noncritical cache writes. That policy is safe only when the primary can handle the fallback load. If Redis is unavailable during a large request burst, bypassing Redis can direct all traffic to the database. Use concurrency limits, load shedding, or a stale local response where the application’s contract permits it. Do not repeatedly retry a failing cache call on the request path without a bounded backoff.

| Strategy | Behavior on a popular expiry | Tradeoff |
|---|---|---|
| No coordination | Every miss loads the primary | Simple code, duplicate work and database spike |
| Single-flight lock | One lock holder loads; others wait | More coordination and timeout handling |
| Serve stale and refresh | Requests get prior value while refresh runs | Lower latency with a bounded stale window |
| Randomized TTL | Expirations are spread across keys | Reduces synchronized expiry across keys, not a single hot key |

Randomized TTL is useful when many different entries were populated together. It does not solve simultaneous requests for one key that has already expired. A single hot key requires coordination, stale serving, or sufficient source capacity.

## How it works in practice

The example below illustrates the coordination flow for a daily availability aggregate. It uses `redis-py`’s client API and two scripts so lock acquisition and release checks happen atomically. The scripts use one lock key. Each request receives a random token, and only the owner can release its lock. Application-specific functions `load_summary` and `record_metric` stand in for the database query and monitoring system.

```python
import json
import secrets
import time
import redis

r = redis.Redis.from_url("redis://localhost:6379/0", decode_responses=True)

acquire_lock = r.register_script("""
if redis.call('SET', KEYS[1], ARGV[1], 'NX', 'PX', ARGV[2]) then
    return 1
end
return 0
""")

release_lock = r.register_script("""
if redis.call('GET', KEYS[1]) == ARGV[1] then
    return redis.call('DEL', KEYS[1])
end
return 0
""")


def get_summary(event_id: str) -> dict:
    cache_key = f"cache:event-summary:{event_id}:v1"
    lock_key = f"lock:event-summary:{event_id}:v1"
    cached = r.get(cache_key)
    if cached is not None:
        return json.loads(cached)

    token = secrets.token_hex(16)
    acquired = acquire_lock(keys=[lock_key], args=[token, 5000])
    if acquired:
        try:
            # Recheck after acquiring in case another loader just populated it.
            cached = r.get(cache_key)
            if cached is not None:
                return json.loads(cached)
            value = load_summary(event_id)
            r.set(cache_key, json.dumps(value), ex=60)
            return value
        finally:
            release_lock(keys=[lock_key], args=[token])

    deadline = time.monotonic() + 1.5
    while time.monotonic() < deadline:
        time.sleep(0.05)
        cached = r.get(cache_key)
        if cached is not None:
            return json.loads(cached)

    return load_summary(event_id)
```

The cache is rechecked after acquiring the lock because the prior owner may have populated the value between the first `GET` and lock acquisition. The lock TTL is five seconds in this illustration, while the waiter gives up after 1.5 seconds. These are sample bounds, not universal values. Production values must follow the actual database timeout and endpoint deadline. The final direct load is a fallback and may duplicate work if the owner remains slow. An alternative is to return a service-level timeout or serve stale data if the endpoint permits it.

The `finally` block attempts release whether the loader succeeds or raises. The compare-and-delete script prevents an expired owner from deleting a replacement owner’s lock. Cache writes should have their own error policy. If the primary query succeeds but Redis `SET` fails, the request may still return the valid primary result and record a cache-write failure. A Redis read connection error should be handled separately from a response error caused by an invalid command or a coding defect. Do not hide programming errors under a broad exception handler.

Handle Redis connection exceptions around `GET`, lock acquisition, cache population, and release. A direct database fallback can preserve availability but needs rate limits or a concurrency semaphore. Record hit, miss, lock-wait, lock-timeout, loader-duration, and cache-write-failure metrics to see whether coordination helps.

:::predict At 12:00 the event-summary key expires. The database records 18 identical aggregate queries in one second; Redis metrics show one lock acquisition, 17 failed acquisitions, and waiters stop after 1.5 seconds. The loader’s measured p95 is 900 ms, but one call ran 2.4 seconds. What does the evidence show, and which control should be reviewed first?
The single lock acquisition and failed attempts show coordination was active, but one loader exceeded the waiter window and the remaining fallback path allowed duplicate database work. The evidence does not show that the lock was ignored. Review the endpoint deadline, bounded waiter behavior, and fallback concurrency together. A 1.5-second wait is longer than the measured p95 but shorter than the observed slow call, so some waiters can time out while the owner is still working. Consider a permitted stale response or a constrained fallback instead of allowing every waiter to issue the same expensive query. Also confirm the lock lease exceeds the expected loader duration with margin and that release checks its unique owner token. Do not simply make the wait unbounded or lengthen every timeout without checking worker capacity and the service deadline.
:::

```oca-lab
{
  "id": "redis-associate-014-stampede-response",
  "type": "branch",
  "title": "Contain an aggregate cache stampede",
  "prompt": "Interpret lock and loader evidence, then choose a bounded response for concurrent readers.",
  "start": "burst",
  "nodes": {
    "burst": {
      "prompt": "After expiry, 18 identical database queries appear in one second. Metrics show one lock acquisition, 17 failed acquisitions, a 1.5-second waiter limit, and one 2.4-second loader. What is the first operational conclusion?",
      "choices": [
        {
          "label": "Coordination worked for one owner, but timed-out waiters fell through to duplicate loads while that owner was still running.",
          "next": "contain",
          "verdict": "best",
          "outcome": "The query burst is tied to the measured timeout path",
          "explain": "The lock metrics show a winner and waiters. The slow loader outlasted the waiter bound, so inspect what waiters do at timeout."
        },
        {
          "label": "The lock key should be deleted manually so all 18 callers can retry immediately.",
          "verdict": "avoid",
          "outcome": "The active loader may lose its coordination",
          "explain": "Manual deletion can permit another owner while the original loader remains active and does not address the duplicate-load fallback."
        }
      ]
    },
    "contain": {
      "prompt": "The endpoint permits serving a previous summary for up to three minutes. The primary is near its concurrency limit. Which response best protects it while keeping the request bounded?",
      "choices": [
        {
          "label": "Serve the permitted stale summary to waiters during refresh, bound the loader lease and request wait, and measure refresh duration and stale serves.",
          "verdict": "best",
          "outcome": "Users receive an allowed response without a duplicate query surge",
          "explain": "The endpoint contract permits bounded staleness. A controlled stale path reduces pressure while explicit lease and wait limits preserve resource bounds."
        },
        {
          "label": "Let each timed-out waiter run the aggregate query, since a database result is always fresher than a cached result.",
          "verdict": "avoid",
          "outcome": "Database saturation is likely to worsen",
          "explain": "The primary is already near its concurrency limit. Freshness does not justify unbounded duplicate work when the service contract permits stale serving."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a lock with no expiration.** A process crash can block future loaders; set a bounded lease.
- **Deleting a lock without checking its token.** A stale owner can remove a newer caller’s lock; compare and delete atomically.
- **Assuming the lock stops every duplicate query.** A loader that exceeds the lease can overlap a later owner.
- **Letting waiters poll indefinitely.** Bound the wait by the request deadline and worker capacity.
- **Retrying every Redis failure aggressively.** Use a controlled fallback and avoid retry storms.
- **Applying locks to every cold key without measurement.** Coordination adds Redis calls and code paths; prioritize expensive hot queries.
:::

:::exam-lens Exam focus
- Explain how simultaneous misses on a popular expired key overload the primary database.
- Select `SET NX` with expiry as the basic lock-acquisition shape.
- Explain why a unique token and atomic ownership check are needed at release.
- Distinguish a Redis cache-read fallback from a cache-write failure policy.
- Choose bounded waiting, stale serving, or a controlled fallback using the endpoint’s latency and freshness requirements.
:::

## Summary

- A stampede occurs when many callers load the same missing hot key at once.
- A short-lived lock lets one caller populate the cache while others wait for a bounded time.
- A unique token and atomic release check protect newer lock owners.
- The lease and waiter timeout must fit the loader duration and request deadline.
- Redis failure policies should distinguish cache reads, cache writes, and programming errors.
- Monitor lock waits and source load to confirm coordination helps in practice.
