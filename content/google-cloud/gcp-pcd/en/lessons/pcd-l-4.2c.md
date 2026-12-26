---
id: pcd-l-4.2c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.2]
lang: en
title: "Cache API results and retry transient failures safely"
summary: "Use bounded caching and exponential backoff while preserving freshness, idempotency, and service quotas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/retry-strategy
    title: "Retry strategy"
    checked: 2026-12-19
    expect: ["exponential backoff", "idempotent"]
  - url: https://cloud.google.com/apis/docs/system-parameters
    title: "System parameters"
    checked: 2026-12-19
    expect: ["quotaUser", "prettyPrint"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A travel application calls a destination metadata API for every page view. The upstream service imposes quotas, and a brief outage causes all clients to retry immediately. The retry storm increases load and makes recovery slower. The team caches stable responses, distinguishes retryable failures, and uses bounded backoff for operations that can safely repeat.
:::

## What you need to know

### Cache only data whose freshness rules are understood

A cache avoids repeated API calls by storing a response for reuse. It can reduce latency, cost, and quota usage. It also introduces staleness and invalidation questions. Identify the data owner, acceptable age, update frequency, and user impact before selecting a time-to-live. A long TTL may be fine for static destination names but not for current reservation availability.

Choose a cache key that includes every input affecting the response, such as resource ID, locale, permission scope, or API version. If authorization differs by user, do not share a cached response across principals unless the content is safe to share. Cache only the fields needed by the application and avoid storing sensitive responses in a broadly accessible cache.

Use cache-aside behavior when the application reads the cache first and fetches the source on a miss. Handle cache failure without losing correctness if the source remains available. A stale-while-revalidate approach can return a recent response while refreshing it, but only when stale data is acceptable. For mutable data, invalidate or update cache entries after a committed change.

### Retry transient failures with bounded backoff

Transient failures can include rate limiting, service unavailability, or a temporary network error. Permanent failures such as invalid credentials, malformed input, or missing permission will not improve by repeating the same request. Classify errors using the API's documented status and retry guidance.

Exponential backoff increases the wait between attempts. Add jitter so many clients do not retry at the same instant. Bound total attempts and total elapsed time. Respect a `Retry-After` header when the API provides it. A retry policy should fit the caller's deadline; retries that exceed the user request timeout waste capacity and can create duplicate work.

### Idempotency determines whether retry is safe

Repeating a read is usually safe, but repeating a create, charge, or state transition may produce duplicate effects. Use idempotency keys or request preconditions where supported. If an API operation is not idempotent and offers no deduplication mechanism, design a reconciliation or status lookup before retrying after an ambiguous timeout.

Retries can multiply across application layers. If the client library retries, the service retries, and a queue redelivers, the total attempts can be much larger than expected. Document retry ownership and calculate the maximum attempts. Monitor retries, latency, quota errors, and cache hit rate to determine whether the policy is helping or amplifying load.

| Condition | Cache choice | Retry choice |
|---|---|---|
| Stable reference data | Longer TTL may be acceptable | Retry transient reads with a bounded policy |
| User-specific permission data | Key by identity or do not share | Avoid retrying authorization failures |
| Rate limited response | Cache if a prior response remains valid | Respect retry guidance and add jitter |
| Non-idempotent create | Avoid caching as a substitute for state | Use idempotency token or query status first |
| Upstream outage | Serve stale data only if business permits | Bound attempts and fail clearly |

## How it works in practice

The destination service caches metadata by destination ID, locale, and API version for a documented short period. Availability data is not cached beyond the time its business owner accepts. The client library applies a bounded retry for transient server errors and rate limiting, while authorization and validation failures return immediately.

```python
for attempt in range(max_attempts):
    try:
        return api.get_destination(destination_id, timeout=5)
    except RateLimited as exc:
        if attempt + 1 == max_attempts:
            raise
        delay = retry_after_or_jittered_backoff(exc, attempt)
        sleep(min(delay, remaining_deadline()))
    except (PermissionDenied, InvalidArgument):
        raise
```

The example shows the decision points, not a complete client implementation. The actual API error classes and retry headers depend on its library. Each call has a deadline, and the total retry budget cannot exceed the user request's time budget. Non-idempotent requests include a stable idempotency key if the service supports one.

The team measures cache hit rate, age, errors, request count, and retry attempts. It tests stale data during an upstream outage and confirms the UI labels the data appropriately. It tests a rate limit response and verifies the client does not retry immediately. A release review checks that multiple application layers are not multiplying retries.

Use cache invalidation when a write changes the source record. A write-through strategy updates the cache after persistence, while cache-aside can delete the key and let the next read repopulate it. The correct approach depends on consistency requirements and concurrency. If two writers update the same record, include a version or timestamp so an older refresh cannot overwrite newer cached data.

Backoff should include randomness because many clients may fail at once after a regional issue or deployment. Without jitter, clients synchronize their retries and create repeated load spikes. Keep retry budgets observable. A service that spends most of its deadline retrying should expose that to operators and callers rather than returning an indistinguishable success with stale data.

A cache also needs an access and invalidation owner. Document which component may populate, update, and evict each key. If a user revokes access, a cached authorization result should not outlive the policy's allowed freshness window. For sensitive data, consider whether an in-memory cache inside one instance is safer than a shared cache, or whether caching is justified at all. Measure cache hit and miss latency separately from the upstream API.

## Case evidence: Retry amplification

A client reports high latency and a burst of repeated requests. The downstream API returns rate-limit responses, and the client retries immediately with no delay. A network interruption is plausible, but packet loss alone does not explain the repeated rate-limit status pattern. Check request IDs, attempt timestamps, response codes, and quota metrics. If retries align with rate-limit responses, use the documented backoff behavior and bounded attempts, and ensure the operation is safe to repeat. Do not retry non-idempotent operations automatically without an idempotency mechanism. If latency persists after retry correction, inspect network and service metrics as a separate cause. Keep retry budgets observable so a future incident can distinguish original demand from retry traffic. Coordinate changes with the API owner and test under a low-volume staging workload.

:::predict Requests arrive at 0, 20, and 40 milliseconds; the first two responses are rate-limit errors and quota is exhausted. What is the safe client-side correction?
Use bounded backoff for the documented transient response and confirm the operation is idempotent or protected by an idempotency key. Immediate retries amplify quota pressure. Continue to inspect network evidence if errors remain after retry behavior is corrected.
:::

:::warning Common pitfalls
- **Caching without a freshness requirement.** Set TTL from data change and user impact.
- **Using an incomplete cache key.** Include all request dimensions and authorization scope.
- **Retrying permission or validation failures.** Retry only documented transient conditions.
- **Retrying immediately.** Use bounded exponential backoff and jitter.
- **Repeating a non-idempotent write after timeout.** Use an idempotency mechanism or check status.
- **Layering independent retry loops.** Calculate the maximum total attempt count.
:::

:::exam-lens Exam focus
- Decide which API responses are safe to cache and for how long.
- Identify when cache keys must include user or request context.
- Distinguish transient and permanent API failures.
- Apply bounded exponential backoff, jitter, and service retry guidance.
- Evaluate idempotency before retrying writes.
:::

## Summary

- Caching reduces API demand but introduces staleness and authorization risks.
- Cache keys must reflect the complete response context.
- Retry only transient failures and respect deadlines and quota guidance.
- Use idempotency keys for operations that may be repeated.
- Monitor cache behavior and retry volume to detect amplification.
