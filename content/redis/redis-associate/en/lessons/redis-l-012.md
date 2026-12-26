---
id: redis-l-012
exam: redis-associate
exam_version: Current Redis Associate Developer Exam Guide, checked 2026-12-13
objective_ids:
- redis-associate-2.1
lang: en
title: Invalidate cached profiles after an update
summary: Update the primary record first, then delete its cache entry so the next read reloads it.
origin: ai-draft
sources:
- url: https://redis.io/docs/latest/develop/use-cases/cache-aside/
  title: Redis cache-aside
  checked: '2026-12-13'
  expect:
  - On updates, the application writes the primary and invalidates the cache key
  - Invalidate on write
- url: https://redis.io/docs/latest/commands/expire/
  title: EXPIRE command reference
  checked: '2026-12-13'
  expect:
  - Sets the expiration time of a key in seconds
  - EXPIRE key seconds
- url: https://redis.io/docs/latest/develop/clients/redis-py/
  title: redis-py guide (Python)
  checked: '2026-12-13'
  expect:
  - Close the Redis connection
  - decode_responses=True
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
A clinic scheduling service caches provider profiles to keep its appointment search responsive. A support ticket reports that a provider's new office phone appears in the staff portal but not in appointment search. The write path updates the database, yet its code does not remove the Redis copy. This lesson uses Python with redis-py, the selected client track for this batch, and focuses on invalidation decisions common to Redis applications.
:::

## What you need to know

### Why invalidation is part of the write path

Cache-aside does not continuously synchronize Redis with the primary database. The application must decide what to do when authoritative data changes. A common sequence is to commit the primary update, then delete the corresponding cache key. The next reader finds no cached value, loads the updated row, and stores the fresh representation. Deleting a key is called invalidation because the application discards a copy it can no longer trust.

The order matters. If code deletes the cache and then the primary update fails, a later read can reload the unchanged database value. That is usually safe, though it may cost an extra primary read. If code updates Redis before the database commit and the commit fails, readers can see a value that was never accepted by the source of truth. Updating the database first and invalidating afterward keeps the database authoritative.

There is a subtle race when reads and writes overlap. A reader can miss, read the old database value, and pause. A writer commits a new value and deletes the cache. Then the earlier reader resumes and writes its old value into Redis. The stale entry can survive until TTL expiration. A simple delete therefore does not provide strict consistency under every concurrent schedule. Short TTLs bound the stale window; applications with stricter needs can add version checks, a coordinated write strategy, or another consistency mechanism. Choose based on the consequences of stale reads, not on the assumption that `DEL` makes the whole operation transactional.

### Invalidate keys by ownership

The application should know which cache keys depend on a changed record. If one profile is represented by `clinic:provider:4821`, deleting that key is direct. If search result pages also cache lists of providers, a profile change might affect many query keys. Options include using short TTLs for result pages, maintaining an index of dependent keys, versioning a namespace, or avoiding caching derived results that are expensive to invalidate correctly. Each option trades read efficiency for write complexity.

Do not use broad key scans in a request handler to find dependencies. A production keyspace can be large, and a scan-plus-delete sequence may be slow or incomplete while concurrent writes occur. Define key ownership and invalidation rules as part of the data model. For example, a write service can publish a profile-changed event for consumers that own additional materialized caches. Such event delivery needs its own retry and observability plan.

### TTL as a safety boundary

Expiration complements invalidation. It ensures a forgotten or missed delete does not leave a value forever, assuming the key was created with expiration. TTL is not an immediate invalidation mechanism: a stale value may still be served until the expiration point. Redis supports expiration when setting a value, and the `EXPIRE` command sets a key's expiration in seconds. Prefer a single `SET` with expiration for a string cache entry when possible. A separate `EXPIRE` is useful for an existing key or other workflows, but the two operations are not a single atomic write.

Choose TTL by evaluating both sides of the tradeoff. A shorter lifetime reduces the maximum time an undiscovered stale value can remain, but increases primary reads and cache churn. A longer lifetime improves reuse for stable records, but raises the impact of missed invalidation. Use different TTLs for data with different freshness expectations rather than setting a universal value without review.

### Compare update strategies

| Strategy | Write behavior | Main concern |
|---|---|---|
| Invalidate after primary commit | Update database, then delete cache key | A failure between steps can leave stale cache until expiry |
| Rewrite cache after primary commit | Update database, then write new cache value | Cache can still fail, and concurrent ordering needs care |
| TTL only | Leave old entry until expiry | Staleness can persist for the full TTL |
| Versioned key | Write a new version and direct readers to it | Version coordination and cleanup add design work |

Invalidation is often simpler than trying to keep every copy continuously aligned. It is not a guarantee of transactional consistency. If a business rule requires every reader to see a committed profile update immediately, the design must make cache participation part of a stronger consistency protocol or bypass the cache for that read.

## How it works in practice

The following illustrative service updates a profile in a transactional database, commits that change, then deletes the cache entry. The repository function represents the database layer and should raise if the update fails. The Redis client is shared by the process and receives configuration from the deployment environment.

```python
import json
import redis

cache = redis.Redis.from_url(
    "redis://cache.internal:6379/0",
    decode_responses=True,
)

def update_provider(provider_id, new_phone, repository):
    # This function commits the authoritative database transaction.
    provider = repository.update_phone_and_commit(provider_id, new_phone)
    if provider is None:
        return None

    key = f"clinic:provider:{provider_id}"
    cache.delete(key)
    return provider

def get_provider(provider_id, repository):
    key = f"clinic:provider:{provider_id}"
    cached = cache.get(key)
    if cached is not None:
        return json.loads(cached)

    provider = repository.get_provider(provider_id)
    if provider is not None:
        cache.set(key, json.dumps(provider), ex=180)
    return provider
```

Here a cache deletion error occurs after the database commit. The service must not report that the database update failed if it actually committed. It should record the cache error, alert according to severity, and rely on a defined recovery mechanism. Options include retrying deletion through a durable job or allowing the three-minute TTL to cap the stale interval. Returning an error to the caller without clarifying commit state can cause a caller to repeat a successful update.

In a controlled test, first populate the key with a profile containing the old phone. Call the update function and verify the database has the new phone and the cache key is absent. Then call the read function and verify it loads the new phone and repopulates Redis. Add a failure test where deletion raises after commit. Confirm that the API reports the committed outcome according to its contract and emits a cache failure metric. Also test a database failure before commit and verify that no cache value is changed.

An operational recovery path should make invalidation failures visible. Record the affected key or a non-sensitive identifier, the database transaction outcome, and the retry status. Avoid putting the profile payload or phone number into a broad application log. A durable retry queue can replay deletion after a transient cache outage. Make the retry idempotent: deleting an already absent key is a harmless way to repeat the operation. Set a retry limit and alert when it is exceeded. If the system chooses TTL as its final backstop, document that stale-read window so support staff know what to expect.

For bulk maintenance, such as correcting provider records from a verified import, avoid issuing one global flush. Process the affected identifiers in bounded batches and invalidate the keys tied to those records. A batch should have progress that can resume after interruption. If the import is large, use a maintenance window or rate control so invalidation and subsequent cache repopulation do not create an avoidable spike against the primary. A cache warming job can help only when the warm set is known and the source of each value is authoritative.

Derived caches make dependencies harder. Suppose search results store a list of provider identifiers and sort order. Changing a phone may not alter membership or ordering, so those result keys might not need invalidation. Changing a provider's location may change which search results include that provider. Document the fields that affect each derived representation. If precise deletion requires tracking every query variant, it may be safer to accept a short result TTL or redesign the cached result. A collection of ad hoc scans over keys is not a dependable dependency index.

TTL observations help distinguish a missing policy from a recently refreshed key. A remaining value near the configured lifetime suggests the entry was just populated. A special response indicating no expiry should prompt review if the design expects every profile entry to expire. Redis time-to-live is a diagnostic of Redis state, not a record of when the database row was last modified. Keep the two concepts separate in incident reports.

Finally, test concurrency assumptions explicitly. A unit test for `delete` verifies the call is made but does not reproduce an in-flight reader. A controlled integration test can pause a loader after it fetches the old record, commit a write and delete the key, then let the loader continue. That test demonstrates whether the selected design tolerates a stale repopulation until TTL. If it does not, write down the stronger mechanism and test its failure cases as well. A design that claims immediate freshness needs evidence under overlapping operations, not just a sequential happy-path test.

Use the Redis command `TTL clinic:provider:4821` during diagnosis to check whether a cached key has an expiration. A key with no expiration is a configuration defect if the design depends on TTL as its stale-data bound. Do not repair a one-off key manually and consider the incident closed. Fix the code path that creates it, and inspect nearby keys with safe operational tooling. Avoid exposing patient or staff contact data in logs while investigating.

Close the lifecycle cleanly in short-lived tools and scripts. The redis-py guide demonstrates `r.close()` after use. Long-running applications generally keep a configured client for reuse and close it during orderly shutdown. Connection cleanup does not replace invalidation, but operational discipline reduces leaked resources in maintenance jobs that perform backfills or targeted cache repair.

:::predict The provider database confirms that office phone `555-0148` was committed at 10:02. Redis still returns `555-0102` at 10:04, and the application log shows no invalidation call after the successful update. A 15-minute TTL is configured. What is the immediate correction, and what does the TTL guarantee?
After confirming the committed primary update, invalidate the provider’s cache entry so the next read reloads the authoritative value. The TTL is a bound on how long that cached entry can remain without a refresh, subject to the configured expiration behavior. It does not make the value fresh immediately after the write. The missing invalidation log identifies a write-path gap, while the stale value is consistent with that gap. Keep the order explicit: commit the primary record, then invalidate. If invalidation fails, record the failure and rely on the documented TTL as a bounded fallback, or use a durable change mechanism when the business requirement needs stronger delivery. Do not delete the cache before a database transaction that might roll back, because a subsequent refill could restore the old primary value.
:::

```oca-lab
{
  "id": "redis-associate-012-profile-invalidation",
  "type": "branch",
  "title": "Resolve a stale provider profile",
  "prompt": "Use the confirmed primary update and cache evidence to select a safe repair sequence.",
  "start": "sequence",
  "nodes": {
    "sequence": {
      "prompt": "The database commit for provider 42 succeeded at 10:02. Redis still holds phone 555-0102, while the primary has 555-0148. The update log has no invalidation event. What should the on-call engineer do?",
      "choices": [
        {
          "label": "Invalidate the provider 42 cache entry after the confirmed commit, then read through the normal cache-aside path and verify 555-0148.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The stale copy is removed and the next read checks the source of truth",
          "explain": "The primary commit is confirmed and the absent invalidation explains the stale response. The normal read path should repopulate from the authoritative record."
        },
        {
          "label": "Change the Redis value directly to 555-0148 and leave the write path unchanged.",
          "verdict": "avoid",
          "outcome": "The visible symptom may clear while the defect remains",
          "explain": "A manual cache edit does not repair the missing invalidation logic and can diverge from later primary changes."
        }
      ]
    },
    "followup": {
      "prompt": "The next read returns 555-0148. The team also confirms the key has a 15-minute TTL. What is the proper incident conclusion?",
      "choices": [
        {
          "label": "Conclude that a 15-minute TTL guarantees every profile remains current for 15 minutes after each update.",
          "verdict": "avoid",
          "outcome": "The freshness guarantee is reversed",
          "explain": "A TTL can allow an old value to remain until expiry. It is not a freshness promise and does not replace write-path invalidation."
        },
        {
          "label": "Record the missing post-commit invalidation as the cause and treat TTL as a maximum stale window, then add a monitored invalidation path.",
          "verdict": "best",
          "outcome": "The cause and recovery bound are both stated accurately",
          "explain": "TTL limits persistence of an old entry but does not guarantee immediate freshness after a primary write. Monitoring makes future invalidation failures visible."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Deleting before committing the primary write.** Commit the database transaction first so a failed update cannot produce confusing state.
- **Assuming deletion guarantees read-after-write consistency.** Consider overlapping readers that can repopulate an old value.
- **Treating a cache delete error as a database rollback.** Track commit outcome and cache outcome separately.
- **Relying only on TTL for important changes.** Set an explicit invalidation path where the freshness requirement demands it.
- **Forgetting derived keys.** Inventory profile detail, search pages, and other cached representations that depend on the changed record.
- **Scanning the whole keyspace on every update.** Design predictable key ownership or use a deliberate dependency mechanism.
:::

:::exam-lens Exam focus
- Choose the primary-update-then-invalidate sequence for cache-aside writes.
- Explain why deletion allows the next read to repopulate from the primary.
- Identify stale-read races and the limits of TTL and simple invalidation.
- Compare direct key deletion with TTL-only and cache rewrite approaches.
- Use redis-py calls for key deletion, reads, writes with expiration, and clean shutdown.
:::

## Summary

- Cache-aside applications own the connection between primary writes and cache invalidation.
- Update and commit the authoritative record before deleting its cached copy.
- TTL bounds stale retention but does not guarantee immediate freshness.
- Concurrent reads can race with invalidation and repopulate an older value.
- Plan invalidation for all dependent keys, including derived query results.
