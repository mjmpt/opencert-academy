---
id: redis-l-016
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-2.3
lang: en
title: Choose expiration and freshness policies
summary: Compare TTL policies, conditional expiration, invalidation, and refresh behavior.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/using-commands/keyspace/
  title: Keys and values (Redis)
  checked: '2026-12-13'
  expect:
  - Every data object that you store in a Redis database has its own unique key
- url: https://redis.io/docs/latest/commands/expire/
  title: EXPIRE command reference (Redis)
  checked: '2026-12-13'
  expect:
  - Set a timeout on key
  - Sets the expiration time of a key in seconds.
  - NX | XX | GT | LT
- url: https://redis.io/docs/latest/commands/set/
  title: Basic set and get operations (redis-py)
  checked: '2026-12-13'
  expect:
  - Sets the string value of a key, ignoring its type.
  - EX seconds
  - KEEPTTL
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
A municipal permit portal caches search results for active applications. A deployment changes the cache refresh path, after which some entries remain longer than the approved freshness window while others vanish soon after a user update. The on-call engineer needs to identify which operations reset deadlines, choose a safe refresh policy, and avoid using expiration as a substitute for invalidation. The course scope is the Redis Associate Developer Python track with redis-py and shared Redis core concepts; Redis states the exam language as English, not Python.
:::

## What you need to know

### Select the deadline policy first

A TTL is useful only when its policy is clear. Ask what event starts the clock, whether a successful refresh starts it again, and whether an update must be visible immediately. A fixed lifetime from initial creation limits how long stale data can survive. A sliding lifetime that is extended after activity can keep frequently used data present, but it can also leave it alive indefinitely. A fixed lifetime after each successful refresh gives the refreshed value a new bounded window.



### Expiration changes are part of command semantics

`EXPIRE` and `PEXPIRE` set relative deadlines. `EXPIREAT` and `PEXPIREAT` use absolute Unix timestamps. `SET` can establish a string value and timeout in a single command using `EX` or `PX`; it also supports absolute `EXAT` and `PXAT`. Absolute deadlines are appropriate when several writes must share a known cutoff, but require careful clock and timestamp handling. For ordinary cache fills, relative time is usually less error-prone.

An existing timeout can be changed by another expiration command. `EXPIRE key seconds NX` sets the timeout only when no timeout is present. `XX` requires a timeout to exist. `GT` changes it only when the new deadline is later; `LT` changes it only when the new deadline is earlier. Redis considers a persistent key as having an infinite timeout for the `GT` comparison. These flags encode explicit deadline constraints and return whether the operation was applied.

The important distinction is replacement versus in-place mutation. `HSET` on a hash changes a field while leaving the key's timeout intact. `SET` replaces a string key's contents and clears its timeout unless a new timeout is given or `KEEPTTL` is specified. `DEL` removes the key, so its expiration is irrelevant. `PERSIST` explicitly removes the timeout while retaining the value. Review the actual command used by a refresh function instead of assuming that all writes treat TTL alike.

### TTL observations are diagnostic snapshots

`TTL` returns remaining seconds and `PTTL` returns milliseconds. The value decreases with time. `-1` indicates a key exists without an expiry; `-2` indicates that the key does not exist. These results should guide diagnosis, not act as a lease or lock. A check followed by a later write can race with another worker. For a user-facing read, attempt the lookup and treat a missing value as a normal cache miss.

Redis expiration is based on server-side time. Expiration metadata is persisted and replicated, and elapsed time continues while the server is stopped. Keep server clocks stable when moving persisted data between machines. This is especially relevant for absolute expiration timestamps and restored datasets. A client host's wall clock does not redefine a relative TTL already set by Redis.

### Expiry, freshness, and workload

A shorter TTL usually bounds stale data sooner but can increase origin reads and rebuild work. A longer TTL can lower repeated query cost but lets stale results persist longer when invalidation fails. Estimate the tradeoff using request volume, query cost, and acceptable staleness. For popular keys, coordinated misses can cause a burst of expensive source queries. A TTL alone does not stop that burst; add a separate stampede-control strategy where needed.



### Python client behavior

redis-py maps server operations to Python methods. `set(..., ex=seconds)` places a seconds expiration on a string write; `setex(name, time, value)` is another form. `expire(name, time)` updates an existing key's relative timeout, while `ttl(name)` returns the server's remaining seconds. The server command semantics remain authoritative, so review Redis documentation for conditional flags and the installed redis-py API for the method signature. Do not convert a server-side error or connection failure into a claim that the key definitely expired.

## How it works in practice

Suppose a search result represents the current active permits for a department and normalized filter set. The service uses a bounded cache key and gives each successful refresh a new ten-minute window:

```python
import json
import redis

client = redis.Redis.from_url("redis://localhost:6379/0", decode_responses=True)
key = "permit-search:dept-18:status-active:sort-updated-v3"
rows = [{"permit": "P-9204", "status": "review"}]
client.set(key, json.dumps(rows), ex=600)
```

The key must include every query dimension that changes the result. The `v3` component can separate the new representation from older cached shapes during a deployment. Expiration eventually cleans up older versioned entries, while an explicit invalidation can remove a known affected key sooner.

When a permit update must become visible immediately, the database update path can delete the exact result key or increment a version component used to build future keys. The service should decide which related searches are affected. Removing a key after the authoritative update avoids a stale cache hit, but there can still be a brief ordering gap if cache invalidation runs before the database transaction commits. Coordinate those operations using the application's consistency design rather than assuming TTL resolves ordering.

During a review, inspect only a known sample key:

```python
seconds = client.ttl(key)
if seconds == -2:
    print("missing or expired")
elif seconds == -1:
    print("unexpected persistent cache entry")
else:
    print(f"remaining seconds: {seconds}")
```

If the output is `-1`, trace the writer for that key. Look for an ordinary `SET` after the expiring write, a code path that calls `PERSIST`, or a refresh that omits its expiration argument. If the output is `-2`, do not infer that Redis failed to retain the entry; it may have expired or been deleted. Compare the creation timestamp in application metrics, the configured TTL policy, and request timing.

For a migration that should set a 20-minute deadline only on keys that currently lack one, use the conditional form deliberately:

```python
changed = client.expire("permit-search:migration:batch-9", 1200, nx=True)
if not changed:
    print("key missing or already had an expiry")
```

A false result is not proof of a particular cause. The key may be absent, or its timeout may already exist. Re-read state if the operation's outcome affects a controlled migration, and account for concurrent writers. Do not apply a blanket `EXPIRE` over a production keyspace without measuring and reviewing the target set.

### Compare refresh approaches

| Policy | Typical operation | Outcome and risk |
|---|---|---|
| Fresh window on every fill | `SET key value EX seconds` | Atomic write and new relative lifetime |
| Keep original deadline on replacement | `SET key value KEEPTTL` | Avoids extension, but a near-expired key stays near expiry |
| Apply timeout only if absent | `EXPIRE key seconds NX` | Avoids replacing existing deadline; requires an existing key |
| Remove an invalidated value | `DEL key` | Forces a miss and rebuild on the next read |
| Make a value persistent | `PERSIST key` | Removes the timeout and may violate cache policy |

```oca-lab
{
  "id": "redis-associate-016-decision-branch",
  "type": "branch",
  "title": "Resolve permit cache freshness",
  "start": "writer",
  "nodes": {
    "writer": {
      "prompt": "The key has the new payload, TTL is -1, and one refresh branch uses plain SET. What should be staged first?",
      "choices": [
        {
          "label": "Restore SET with EX 600 in every refresh branch and verify a controlled key.",
          "next": "update",
          "verdict": "best",
          "outcome": "Evidence interpreted",
          "explain": "The payload is current, but the writer removed the deadline. Repair that path."
        },
        {
          "label": "Apply EXPIRE with a guessed duration across the entire database.",
          "verdict": "avoid",
          "outcome": "Next diagnostic selected",
          "explain": "One sample does not establish policy for unrelated keys."
        }
      ]
    },
    "update": {
      "prompt": "After the writer fix, an accepted permit update must be visible immediately. What should the update path do?",
      "choices": [
        {
          "label": "Set a very short TTL and leave the update path unchanged.",
          "verdict": "avoid",
          "outcome": "Operational result interpreted",
          "explain": "Short expiry still does not guarantee immediate visibility."
        },
        {
          "label": "Invalidate the affected result after the authoritative update commits, then verify the next read rebuilds it.",
          "verdict": "best",
          "outcome": "Safe action selected",
          "explain": "Targeted invalidation handles the business event; TTL remains a fallback."
        }
      ]
    }
  },
  "trademark": "Redis is a trademark of Redis Ltd. OpenCert Academy is not affiliated with or endorsed by Redis Ltd."
}
```

### Worked incident: permit results diverge after deployment

At 09:12, an analyst reports an outdated permit status. The database row changed at 09:04, the search cache refreshed at 09:08, and a sampled result now reports `TTL -1`. A second key in the same family reports 322 seconds. The deployment diff shows plain `SET` in one refresh branch and an expiration-bearing write in another. Two explanations compete: stale source data or deadline loss. The cached payload matches the newer database status, which weakens the stale-read explanation for this sample. Persistent TTL and branch-specific code support deadline loss.

The team separates the requirements. Each successful refresh should start a fresh 600-second window, so both writer branches use the same value-plus-expiration operation. An accepted permit update must affect relevant searches promptly, so the update handler invalidates affected keys after the authoritative change commits. Expiration is retained as a fallback if invalidation is missed. The team does not sweep the database because the sample does not establish that every key belongs to this cache family.

During the change window, the owner tests a normal refresh and an update independently. TTL is positive after refresh and decreases over time. The update removes the old result or selects a new versioned key, and the next miss rebuilds from current data. The incident record includes writer path, pattern, timestamps, and test evidence. This resolves both hypotheses without treating one TTL reading as a database-wide finding.

:::predict A permit result has 480 seconds remaining. A refresh uses ordinary `SET`, and the next `TTL` is `-1`. The product needs a ten-minute bound and immediate visibility after updates. Which two policies address these requirements?
Give every refresh a new 600-second expiration in the write, and separately invalidate or version affected results after the authoritative update commits. TTL bounds age but cannot ensure immediate visibility. `KEEPTTL` would carry the old deadline, while a broad expiration sweep is not justified by one sample.
:::


:::warning Common pitfalls
- **Using expiration to meet an immediate freshness requirement.** Invalidation or versioning is needed when a source update must appear now.
- **Assuming refresh means the same deadline policy everywhere.** Decide whether each refresh restarts, preserves, or conditionally changes the clock.
- **Treating `TTL` as a safe precondition for a later operation.** The value is only a snapshot and concurrent clients can change the key.
- **Forgetting that replacement clears expiry.** Audit `SET` calls and preserve or reset the lifetime intentionally.
- **Applying bulk expiration without a reviewed target set.** Confirm key selection, expected result, and rollback plan before a production migration.
- **Ignoring origin load after shortening TTLs.** Track misses and rebuild traffic as well as freshness.
:::

:::exam-lens Exam focus
- Choose relative or absolute expiration based on the stated deadline requirement.
- Determine how `SET`, `KEEPTTL`, `PERSIST`, and in-place updates affect a key's TTL.
- Interpret `TTL` and `PTTL` outputs without confusing missing and persistent keys.
- Distinguish bounded staleness from explicit invalidation and stampede prevention.
:::

## Summary

- Define whether activity or refresh restarts a TTL before implementing it.
- Use key design and invalidation to handle freshness dimensions beyond age.
- Replacement writes can clear expiry, while in-place mutations preserve it.
- Conditional expiration flags apply only when their stated conditions hold.
- TTL inspection is a diagnostic snapshot, not a guarantee about a later request.
- Monitor cache freshness and origin load together after changing policy.
