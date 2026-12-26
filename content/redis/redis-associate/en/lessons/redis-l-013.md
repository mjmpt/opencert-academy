---
id: redis-l-013
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-2.2
lang: en
title: Cache stable query results with deliberate keys and expiry
summary: Build a redis-py cache for repeated search results while preserving query identity, freshness, and safe
  invalidation.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/use-cases/cache-aside/redis-py/
  title: Redis cache-aside with redis-py (Redis)
  checked: '2026-12-13'
  expect:
  - application checks Redis first and only falls back to the primary on a miss
  - result is written back to Redis with a TTL
- url: https://redis.io/docs/latest/develop/use-cases/cache-aside/
  title: Redis cache-aside (Redis)
  checked: '2026-12-13'
  expect:
  - caching only the data that is actually requested
  - invalidates the cache key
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
A regional parts distributor runs a Python API that searches a relational catalog by category, warehouse, and availability. Morning dispatch staff repeat the same searches, and the database team sees those identical queries dominate read traffic. The API team wants Redis to hold only requested result pages, while catalog edits become visible within a bounded time.
:::

## What you need to know

### The query is part of the key

A cache entry is correct only when its key represents every input that can change the result. For a search page, that can include normalized category, warehouse, sort order, page size, page number, and any visibility or locale boundary. If the key omits warehouse, a request for the East depot can receive the West depot’s result. If it omits sort order, a sorted request can reuse an unsorted page. Treat the key design as a compact description of the query, not as a convenient label.

Normalize equivalent inputs before building the key. For example, category values can be lowercased and whitespace trimmed if the database treats them as equivalent. Do not normalize values whose semantics differ. Include a schema or version marker when the serialized result shape changes, such as `v2`, so old values are not interpreted using a new decoder. Avoid putting untrusted raw query text directly into an unbounded key namespace. A digest of a canonical representation keeps key length manageable, while a readable prefix supports operations.

### Cache-aside and the freshness contract

In cache-aside, the application checks Redis first. A hit returns the cached value; a miss runs the authoritative query and stores its result with a TTL. Redis’s cache-aside guide describes this as TTL-bounded staleness. The TTL is not a promise that data remains fresh until expiry. A primary update can make the cached value stale immediately, so the write path should invalidate affected keys when the application knows which results changed.

Search results are often harder to invalidate than a single record. A product price change may affect every category page that includes the product, while an inventory change may affect only a warehouse availability filter. Choose an explicit strategy: delete known result keys, increment a version component for a bounded result family, or accept a short stale window through TTL. The right choice depends on what the API promises. Never describe a TTL as strong consistency.

Caching only requested result sets limits wasted storage, but pagination creates many possible keys. Track hit rate, memory use, query duration, and key cardinality. A very short TTL can make the application repeatedly recompute expensive searches. An excessively long TTL increases the time stale results may be served after an update. Select a value from the endpoint’s freshness requirement and observed query pattern, then measure it.

### Serialization and empty results

Redis stores bytes or strings for ordinary string values. A Python API therefore needs a consistent serialization format. JSON is useful for simple arrays of rows, but encode numeric values and nullable fields consistently. If a query returns no rows, decide whether to cache an empty result. Caching an empty list prevents repeated database work for a genuinely empty query. It can also hide a newly-created matching record until the TTL expires unless the create path invalidates the relevant result keys. A cached empty result is different from a missing Redis key, so encode it explicitly.

Keep the cached representation separate from the response envelope if request-specific fields such as trace identifiers or current timestamps are added per call. Otherwise, those fields become misleading shared data. Do not cache authorization decisions under a key that lacks the caller or access scope. A shared result key is safe only when every caller who can hit it is entitled to see the same rows.

### Expiration and invalidation choices

`redis-py` exposes the `ex` parameter on `set` for expiry in seconds and `px` for milliseconds. Supplying expiry while writing avoids a gap between storing a result and setting its expiration. The Redis cache-aside example also shows structured data stored in a hash and assigned a TTL. Choose one coherent representation for each key. If using a string containing JSON, use `set(..., ex=...)`; if using multiple hash commands, make sure expiration is set as part of the same controlled write sequence.

Invalidation after a successful primary write is usually easier to reason about than updating every cached page. The sequence matters: commit the primary update, then delete or version-out affected cache entries. If invalidation happens before the database commit and that commit fails, a later cache fill can restore the old primary value. If invalidation is lost after a successful commit, TTL remains the backstop. For workflows that need stronger delivery guarantees, use a durable change event or outbox; do not assume two independent writes are atomic together.

| Approach | Useful when | Main cost |
|---|---|---|
| TTL only | A small stale window is acceptable | Data can remain stale until expiry |
| Delete affected keys | The application can identify impacted entries | Query-to-key mapping can be large |
| Versioned key family | Many related pages need one invalidation point | Old versions remain until expiry |
| Rewrite cached pages | The result set and update effects are fully known | More complex race and partial-update handling |

## How it works in practice

For this example, the endpoint returns a list of product identifiers and quantities, and the response is safe to share across callers authorized for the same warehouse. The application-owned `query_catalog` function performs the primary lookup; its connection and SQL details remain outside this caching example. The key uses a canonical parameter string and a SHA-256 digest. The code caches the empty list too, because an empty response is a valid result, and gives each entry a 45-second bound chosen for this endpoint’s stated freshness policy.

```python
import hashlib
import json
import redis

r = redis.Redis.from_url("redis://localhost:6379/0", decode_responses=True)


def result_key(category: str, warehouse: str, page: int, size: int) -> str:
    canonical = json.dumps(
        [category.strip().lower(), warehouse, page, size, "name-asc", "v1"],
        separators=(",", ":"),
    )
    digest = hashlib.sha256(canonical.encode("utf-8")).hexdigest()
    return f"cache:catalog-search:{digest}"


def search(category: str, warehouse: str, page: int, size: int) -> list[dict]:
    key = result_key(category, warehouse, page, size)
    cached = r.get(key)
    if cached is not None:
        return json.loads(cached)

    rows = query_catalog(category, warehouse, page, size)
    r.set(key, json.dumps(rows, separators=(",", ":")), ex=45)
    return rows
```

The `is not None` check is important when an encoded empty list is stored as the nonempty string `[]`. A truthiness check on the decoded list would treat a legitimate empty result like a miss and query the database every time. The key includes page and size because those change the returned rows. The example uses an explicit sort marker so a future second sort order cannot collide. The `v1` marker can be advanced if the row schema or query semantics change.

After an administrator changes a product’s category or availability, the application may not know every search key that contains it. If the endpoint tolerates up to 45 seconds of stale search results, the TTL provides a bounded fallback. If immediate removal is required, use a result-family version or maintain a deliberate mapping of dependencies. A plain `DEL` of one product-detail key does not invalidate arbitrary search pages that contain that product.

:::predict Dispatch reports that an East warehouse search for category `cables`, page 1, returned an item stocked only in the West warehouse. The cache key recorded in the request trace contains category, page, and page size, but no warehouse. A direct database query with the East filter returns a different list. Which competing explanation fits the evidence, and what should change?
The missing warehouse component is the strongest explanation. The trace shows two requests with different result-changing inputs can share a cache key, while the authoritative query distinguishes them. Include warehouse in the canonical query identity, along with every other filter, ordering rule, page, page size, and access boundary that changes the result. Then expire or invalidate the affected incorrect entries using the application’s safe maintenance path. A database replica delay could explain a data difference in other circumstances, but it does not explain why the cache key omits a required filter. Preserve a clear distinction between cached empty results and misses, and test that otherwise identical East and West searches generate different keys. Avoid broad key deletion without confirming the affected namespace and operational impact.
:::

:::warning Common pitfalls
- **Keying only by endpoint name.** Include all result-changing filters, pagination, sorting, and authorization scope.
- **Treating a missing key and an empty result as identical.** Encode empty results and test the cache with zero-row queries.
- **Using a long TTL without stating the freshness contract.** Tie expiry to a business tolerance and measure hit rate and staleness.
- **Invalidating before the primary commit.** Commit authoritative data first, then invalidate, with TTL as a recovery bound.
- **Caching caller-specific content under a shared key.** Include the permission boundary or avoid caching the result.
- **Using cache keys as a database of every possible query.** Cache observed requests and monitor key growth.
:::

:::exam-lens Exam focus
- Trace a cache-aside read from Redis hit through primary lookup and cache population.
- Identify query parameters that must distinguish cached result keys.
- Choose between TTL, explicit invalidation, and a versioned key family based on freshness needs.
- Recognize why an empty result can be cached and why it must differ from a cache miss.
:::

## Summary

- Cache-aside queries Redis first and loads the primary only on a miss.
- A result key must encode all inputs and access boundaries that change returned data.
- TTL bounds stale lifetime but does not make cache and primary writes atomic.
- Explicit invalidation and TTL solve different parts of freshness management.
- Cache only requested results and observe hit rate, latency, staleness, and key growth.
