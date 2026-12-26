---
id: redis-l-011
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-2.1
lang: en
title: Load requested catalog records with cache-aside
summary: Use redis-py to check Redis, load catalog data on a miss, and bound cached staleness.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/use-cases/cache-aside/
  title: Redis cache-aside
  checked: '2026-12-13'
  expect:
  - caching only the data that is actually requested
  - the application reads from Redis on every request
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python)
  checked: '2026-12-13'
  expect:
  - All responses are returned as bytes in Python
  - To receive decoded strings, set decode_responses=True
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
A regional parts distributor serves a product detail API from a relational database. Morning traffic repeatedly requests the same popular items, and database read latency rises during inventory imports. The team wants Redis to hold only requested records, while the database remains authoritative. This lesson uses Python with redis-py, the selected client track for this batch, alongside Redis concepts common to all tracks.
:::

## What you need to know

### The cache-aside sequence

Cache-aside leaves cache decisions in the application. For each read, the application builds a key, asks Redis for that key, and returns a hit without querying the primary database. If Redis reports a miss, the application loads the record from the database, stores a representation in Redis, and returns it. The next request can use the cached copy. A record that nobody requests need not be copied into Redis, which helps keep the cache focused on the working set.

The database remains the source of truth. Redis is an acceleration layer that may be empty, lose data, or contain an older value. Application code must therefore have a database fallback. A cache outage should not be misinterpreted as a record that does not exist. Handle Redis connection errors separately from a Redis miss, according to service policy. A system may serve from the database during a cache outage, or may fail requests if the primary cannot safely absorb that traffic.

### Keys, values, and expiration

A cache key identifies both the kind of object and its stable identifier. `catalog:product:4821` is clearer than `4821`, especially when Redis holds several data categories. If multiple environments or tenants share a Redis deployment, include a namespace that prevents accidental overlap. Do not put credentials or unnecessary personal data in key names.

The value can be serialized as JSON or represented with a Redis Hash. A string value containing JSON is simple when the application reads and writes the whole object. A Hash supports field access and updates, but adds a schema choice the application must maintain. Keep the serialization format explicit. If fields or meaning change, consider a versioned key prefix so a new application does not decode an old value incorrectly.

Set a time to live (TTL) when populating the key. TTL gives an upper bound on how long an untouched value can remain in the cache. It does not guarantee that data is fresh during that period. If a product can change in the database, an entry may be stale until invalidation or expiration. Choose a TTL from the business tolerance for staleness and the acceptable load on the primary. A very short TTL increases misses. A long TTL can preserve stale information for longer when an invalidation path fails.

### The client track and response types

The exam guide treats Python with redis-py as a separate client track. The Redis command concepts remain useful across tracks, but the code examples here use Python APIs. The Redis `redis-py` guide notes that replies are bytes by default. Setting `decode_responses=True` makes textual values easier to consume, as long as the application is storing textual data. If binary payloads are required, leave decoding disabled or handle bytes deliberately.

`Redis` client objects manage connections for commands. Create a client with the correct endpoint and credentials supplied through the application's configuration system. Avoid embedding production credentials in source code. Client calls such as `get`, `set`, and `delete` map to Redis operations. The Python result for a missing key is `None`; that is different from the string value `"None"` and from an empty string. Preserve this distinction in branching logic.

### Cache outcomes to distinguish

| Outcome | Meaning | Application action |
|---|---|---|
| Hit | Redis returned a cached value | Decode and return it |
| Miss | Key has no current value | Read the authoritative database and populate cache |
| Missing database record | Primary confirms no record | Return the API's not-found result, optionally cache a short sentinel by policy |
| Redis error | Cache operation failed | Apply the defined outage policy, do not call it a normal miss silently |

Separating these cases makes metrics useful. A high miss rate can signal an unsuitable TTL, key churn, a cold cache, or a cache bypass. A high Redis error rate is a different operational issue. Count cache hits, misses, database fallback latency, and errors without logging sensitive cached values.

## How it works in practice

For a product endpoint, the handler first checks Redis. The loader is deliberately small and stands for a parameterized database query. The code below stores a JSON string and gives it a five-minute TTL. The value is not a promise that five minutes is always correct for every catalog. It is an example policy that the product owner must approve.

```python
import json
import redis

cache = redis.Redis.from_url(
    "redis://cache.internal:6379/0",
    decode_responses=True,
)

def load_product_from_database(product_id):
    # Replace with a parameterized query in the application.
    return {"id": product_id, "name": "Bearing kit", "price_cents": 2499}

def get_product(product_id):
    key = f"catalog:product:{product_id}"
    cached = cache.get(key)
    if cached is not None:
        return json.loads(cached)

    product = load_product_from_database(product_id)
    if product is None:
        return None

    cache.set(key, json.dumps(product), ex=300)
    return product
```

The first request for `4821` misses, performs the database read, then writes a value with expiration. A second request before expiry can return the decoded object without the database call. The `ex` argument expresses seconds. Redis `SET` accepts an expiration option, so storing the value and its TTL in one command avoids a gap where the value exists without its intended lifetime. If the application instead issues a plain `SET` and then separately issues `EXPIRE`, a process interruption between operations can leave an unbounded key.

Consider how the key changes when the request includes a locale or an authorization boundary. If the displayed product name is localized, a key based only on the product identifier could return one locale's cached representation to another caller. Include every input that changes the representation, such as a normalized locale code. If a response contains customer-specific pricing, avoid caching it under a public product key. Either include a safe customer scope in the key or keep that result outside this shared cache. Key design is part of correctness because Redis returns exactly the value associated with the key. It does not infer which query parameters shaped the response.

Serialization also affects what a hit means. JSON numbers, booleans, null values, and strings have distinct types. `json.loads` restores those types from the stored JSON representation. If a service changes field names, a reader may encounter an older entry created by a previous release. Versioned prefixes such as `catalog:v2:product:4821` let a deployment avoid interpreting an incompatible value. Old keys can expire under their existing TTL. This approach consumes some temporary extra memory, so use it when the schema change warrants a clean transition.

Do not silently turn every cache exception into a miss without considering load. During an outage, all requests could then fall through to the primary at once. A controlled fallback may use a concurrency limit, a short circuit, or a request rejection policy. These controls belong to the service reliability design and should be tested under expected traffic. For this objective, know the core distinction: a miss is a successful Redis response indicating no entry, while a connection failure means the cache lookup did not complete successfully.

Instrument the sequence with counters rather than raw values. A hit counter increments after a non-null result. A miss counter increments after a successful lookup returns no value. A database fallback counter records primary reads caused by misses, while a separate error counter captures cache exceptions. Compare these with database latency and throughput during the traffic window. If hits are high but latency remains poor, serialization cost, network placement, or a slow downstream step may dominate. Caching reduces a particular repeated lookup; it does not make the entire API fast automatically.

Test each branch with controlled data. Start with a known product absent from Redis and verify one primary read. Repeat the request and verify a cache hit. Delete the cache key and repeat to confirm the loader runs again. Also test a missing product and a Redis connection failure. The failure behavior should match the service's reliability requirements. For example, a small internal catalog may fail closed, while a public read endpoint may permit a bounded database fallback during a brief Redis outage.

Observe TTL with `TTL catalog:product:4821` in a controlled environment. A nonnegative response indicates remaining seconds; Redis can also return special values when a key is absent or has no expiration. Use this check to diagnose policy behavior, not to make application correctness depend on a timing snapshot. Expiration can occur between a diagnostic read and the next request.

:::predict At 09:10, an item detail request returns from Redis in 4 ms and the database query counter does not increase. At 09:12, a different item request misses Redis, the database returns the record, and a Redis write follows. At 09:13, Redis is unreachable and the API returns a database-backed record while logging a cache connection error. Which observations are hits, misses, and failures, and which one means the item does not exist?
The first request is a cache hit. The second is a normal miss followed by a database load and cache population. The third is a Redis availability failure with a successful fallback. None of these observations alone means the item is absent. A genuine not-found result comes from the authoritative lookup after a miss, represented distinctly from a Redis connection error. Keep metrics separate for hit, miss, Redis error, database not-found, and cache-write failure. This lets the team see whether fallback is protecting users while increasing database load. Do not turn a connection exception into an empty record or negative-cache it as though the primary confirmed absence. The service’s fallback policy should also account for primary capacity during a prolonged Redis outage.
:::

:::warning Common pitfalls
- **Treating a miss as a negative record.** Query the primary before returning not found. A cache miss says only that Redis has no cached value.
- **Writing cache before the primary is authoritative.** In this read flow, populate only from a successfully read primary result.
- **Storing values without TTL.** Use a deliberate expiration policy so abandoned entries do not persist indefinitely.
- **Picking a TTL without a freshness requirement.** Ask how stale the response may be, then evaluate the resulting miss load.
- **Assuming the cache is always reachable.** Define and test the Redis error path independently from a normal miss.
- **Confusing bytes with text.** Set `decode_responses=True` for text values or decode bytes explicitly.
:::

:::exam-lens Exam focus
- Identify the cache lookup, primary fallback, cache population, and return sequence.
- Explain why the database remains authoritative in cache-aside.
- Select TTL behavior that reflects the application's tolerance for stale values.
- Distinguish a Redis miss from a missing database record and a Redis error.
- Recognize the redis-py response decoding behavior and its configuration.
:::

## Summary

- Cache-aside loads values on demand and checks Redis on each application read.
- A miss triggers a primary lookup, then a cache write for a valid result.
- TTL bounds how long an untouched entry remains, but write invalidation may be needed sooner.
- Redis errors and misses require distinct handling and metrics.
- This batch uses Python redis-py while teaching Redis behavior shared across programming tracks.
