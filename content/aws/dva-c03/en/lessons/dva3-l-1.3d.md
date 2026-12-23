---
id: dva3-l-1.3d
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.3]
lang: en
title: "Caching strategies with Amazon ElastiCache and DynamoDB Accelerator"
summary: Lazy loading, write-through and TTL strategies, ElastiCache engines, DAX for DynamoDB, and where else caching fits on AWS.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies (Amazon ElastiCache)"
    checked: 2026-12-13
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html
    title: "In-memory acceleration with DynamoDB Accelerator (DAX)"
    checked: 2026-12-13
    expect: ["dax", "microsecond"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
    title: "Cache settings for REST APIs in API Gateway"
    checked: 2026-12-13
    expect: ["cache", "ttl"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Read-heavy catalog queries spike database CPU during promotions
A news site reads the same 2,000 popular articles from a database thousands of times a minute. The database CPU is at 80 percent and page times have doubled. Editors also complain that after they fix a typo the old text still shows for an hour. A cache will fix the load, but the wrong strategy brings stale data, a cold start after a restart, or a cache that fills with articles nobody reads. You will choose a caching strategy and a service.
:::

## Compare Amazon ElastiCache and DynamoDB Accelerator (DAX)

### Why cache

A **cache** keeps frequently read data in fast memory close to the application. It reduces read load on the database, cuts latency from milliseconds to microseconds or sub-millisecond, and lowers cost. The price is **staleness** (the cache can disagree with the database) and extra moving parts. Caching works best for data that is read often, changes rarely and can tolerate being briefly out of date.

### Amazon ElastiCache

Amazon ElastiCache is a managed in-memory data store. It supports **Valkey** and **Redis OSS** compatible engines and **Memcached**. In the exam context:

| | Redis OSS / Valkey | Memcached |
|---|---|---|
| Data structures | Strings, hashes, lists, sets, sorted sets, streams | Simple key-value |
| Persistence and replication | Yes (replicas, Multi-AZ failover, snapshots) | No |
| Multi-threaded | Not the main point | Yes, scales across cores |
| Typical use | Sessions, leaderboards, pub/sub, rich caching | Simple, large-scale object cache |

If you need replication, automatic failover, backups or data structures such as sorted sets, choose the Redis-compatible engine. If you only need a simple, horizontally partitioned object cache, Memcached works. ElastiCache lives inside your VPC. Clients connect through the cluster endpoint and the security group must allow the application.

### Caching strategies

The ElastiCache documentation describes these:

1. **Lazy loading** (also called cache-aside): the application checks the cache first. On a **hit** it returns the value. On a **miss** it reads the database, writes the value into the cache, and returns it. Only data that is requested ends up in the cache, and a cache failure is survivable because the app falls back to the database. Drawbacks: the first request is slower (a miss costs three trips), and data can become stale because nothing updates the cache when the database changes.
2. **Write-through**: whenever the application writes to the database it also writes to the cache. This can keep both stores aligned when both writes succeed. A failure between the database and cache writes can still leave stale or missing cache data. Invalidate or repair the key when either write fails. Drawbacks: a write penalty, a lot of data that may never be read, and a new or restarted cache node is empty until written, so you usually combine it with lazy loading.
3. **Adding a TTL** (time to live): every cached item expires after a set time. Combined with lazy loading, it bounds staleness: even if the cache is not invalidated, the item is refreshed after the TTL. Choose the TTL from how long stale data is acceptable (seconds for prices, hours for article text).

A common mix is lazy loading plus TTL, with explicit **invalidation** (delete the key) when the application updates the data. Use jittered TTLs so thousands of keys do not expire at the same instant and create a **thundering herd** on the database.

### DynamoDB Accelerator (DAX)

**DAX** is a fully managed, in-memory cache **built for DynamoDB**. It sits between your application and DynamoDB and serves eventually consistent reads in **microseconds**, even at millions of requests per second. It is API compatible: you replace the DynamoDB client with the DAX client and keep the same calls. It has an **item cache** (for `GetItem` and `BatchGetItem`) and a **query cache** (for `Query` and `Scan` results). Writes go through DAX to DynamoDB (write-through behavior). Strongly consistent reads and transactional reads bypass the cache and go to DynamoDB. DAX does not help write-heavy workloads or applications that need strong consistency. For caching a relational database or arbitrary computed results, use ElastiCache instead.

### Other caches on AWS

- **API Gateway** caching (REST APIs): a per-stage cache with a TTL, keyed on the request, that avoids calling the backend.
- **Amazon CloudFront**: caches content at edge locations close to users, based on a cache key and TTL (see the optimization lessons).
- **Application-level cache**: a local in-process map for small, rarely changing data such as configuration, with the limits that each instance has its own copy. In Lambda, a variable outside the handler works as a per-environment cache.
- **Amazon S3 plus CloudFront** for static assets.

**Caching per-user data under a shared key.** One user sees another's data. Include the user or tenant in the key.

## Apply cache-aside, write-through, and TTL invalidation patterns

Implement lazy loading with a TTL and invalidation. The example uses the `redis` client for Python against an ElastiCache endpoint:

```python
import json, random
import redis                      # works with Valkey and Redis OSS engines

cache = redis.Redis(host="articles.abc123.use1.cache.amazonaws.com",
                    port=6379, ssl=True, decode_responses=True)

BASE_TTL = 3600

def get_article(article_id: str) -> dict:
    key = f"article:{article_id}"
    cached = cache.get(key)
    if cached:                                   # hit
        return json.loads(cached)
    article = load_from_database(article_id)     # miss: read the source of truth
    ttl = BASE_TTL + random.randint(0, 300)      # jitter avoids synchronized expiry
    cache.setex(key, ttl, json.dumps(article))
    return article

def update_article(article_id: str, data: dict) -> None:
    save_to_database(article_id, data)
    cache.delete(f"article:{article_id}")        # invalidate so editors see fixes at once
```

The editors' typo fix now shows immediately because `update_article` deletes the key. If you prefer write-through, replace the delete with `cache.setex(f"article:{article_id}", BASE_TTL, json.dumps(data))` after the database write.

Create the cluster (Redis-compatible replication group with a replica for failover):

```bash
aws elasticache create-replication-group \
  --replication-group-id articles \
  --replication-group-description "article cache" \
  --engine valkey --cache-node-type cache.t4g.small \
  --num-cache-clusters 2 --automatic-failover-enabled \
  --transit-encryption-enabled --at-rest-encryption-enabled
```

For a DynamoDB-backed product catalog, you would instead create a DAX cluster and change only the client construction. For example, with the `amazondax` package in Python:

```python
import amazondax
dax = amazondax.AmazonDaxClient.resource(endpoint_url="daxs://catalog.abc123.dax-clusters.eu-west-1.amazonaws.com")
table = dax.Table("Products")
item = table.get_item(Key={"sku": "A-100"})["Item"]   # served from the item cache when present
```

Measure afterward: watch the cache hit ratio, evictions and database read load. A low hit ratio means the TTL is too short, the keys are too specific, or the working set does not fit in memory.

:::predict A DynamoDB-backed product catalog needs microsecond read latency with minimal code changes. Which cache fits best?
DynamoDB Accelerator (DAX) provides an in-memory, API-compatible cache designed specifically for DynamoDB.
:::

:::warning Avoid caching rapidly changing strongly consistent data blindly
- **No invalidation plan.** Users see stale data until the TTL ends. Delete or update keys on writes, and choose a TTL that matches the business tolerance.
- **Caching with no TTL.** The cache fills with stale, unused data and evicts useful keys.
- **Identical TTLs for many keys.** A mass expiry sends a spike to the database. Add jitter.
- **Using DAX for strongly consistent reads.** Those bypass the cache and gain nothing.
- **Using a cache as the only copy.** Caches are disposable. The database stays the source of truth.
- **Putting ElastiCache outside the app's network path.** It is VPC-only. A Lambda function needs to be in the VPC (with a route to it) to reach it.
:::

:::exam-lens Pick DAX for DynamoDB microsecond reads versus ElastiCache
- Choose lazy loading, write-through, or a TTL from stated needs (freshness, write cost, resilience to cache failure).
- Pick DAX for read-heavy, eventually consistent DynamoDB access, and ElastiCache for other databases or richer structures.
- Choose Redis-compatible versus Memcached from the need for replication, persistence and data types.
- Recognize where API Gateway or CloudFront caching removes backend load.
- Spot staleness, cold-cache and thundering-herd problems.

Key takeaways:

- Caches trade freshness for speed and database relief.
- Lazy loading fills the cache on demand. Write-through updates the cache with the database write when both succeed. Failures between the writes can still leave stale or missing data. A TTL bounds staleness.
- ElastiCache offers Valkey and Redis OSS compatible engines and Memcached. DAX is the DynamoDB-specific, API-compatible cache.
- Strongly consistent reads bypass DAX.
- Invalidate on write, add jitter to TTLs and key the cache correctly.
:::
