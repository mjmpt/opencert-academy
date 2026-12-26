---
id: gcpnet-l-020
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-3.2
lang: en
title: Choose Cloud CDN origins and cache behavior
summary: Select supported origins and control caching for public, private, and changing content.
origin: ai-draft
sources:
- url: https://cloud.google.com/cdn/docs/overview
  title: Cloud CDN overview
  checked: '2026-12-13'
  expect:
  - Cloud CDN
  - cache invalidation
- url: https://docs.cloud.google.com/cdn/docs/setting-up-cdn-with-bucket
  title: Set up Cloud CDN with a backend bucket
  checked: '2026-12-13'
  expect:
  - backend bucket
  - Cloud Storage bucket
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
A publisher serves product images and public release notes to customers in several countries. The current service sends every request to a regional origin, creating avoidable latency. The team wants edge caching for public assets while keeping personalized account responses out of shared caches. You need to choose an origin pattern and define cache behavior the content team can operate safely.
:::

## What you need to know

### What Cloud CDN adds

Cloud CDN uses Google's edge infrastructure to cache eligible content close to users. It is configured with a supported load-balancing backend, such as a backend service or backend bucket, depending on the origin design. A backend bucket commonly connects a load balancer to Cloud Storage content. A backend service represents supported serving endpoints such as VM or container-backed capacity. The origin choice follows where the content lives and how it is produced.

Caching can reduce repeated origin work and improve delivery distance, but it does not make every response cacheable. Response headers, cache mode, request properties, and Cloud CDN settings influence whether an object can be stored and how long it remains fresh. Dynamic or personalized responses need particular care. If a response contains a user's private data, shared caching must not expose it to another user. Establish a clear content classification: public immutable assets, public frequently updated content, and private or personalized responses.

A cache hit is a response served from a cache location. A cache miss requires retrieval from the configured backend. Cache behavior should be measured using cache metrics and response headers rather than inferred from a page loading quickly once. Warm and cold paths differ. A popular object may be served from cache while a new version or a less-used object still reaches the origin.

### Cache keys, headers, and freshness

HTTP caching headers communicate freshness and validation rules. `Cache-Control` directives and object metadata can influence how intermediaries treat a response. Configuration can also set cache modes and TTL behavior for supported backends. Understand which source of cache metadata applies in the selected mode. Do not copy a TTL from a different deployment without checking how the backend and Cloud CDN interpret it.

The cache key determines which requests can share a cached object. Host, path, and selected query parameters may affect that key according to configuration. If an image variant depends on a query parameter that is ignored, users may receive the wrong representation. If irrelevant parameters are all included, the cache may fragment into many nearly identical entries. Decide which request components change the content and configure the key accordingly.

Freshness is a correctness decision. Immutable files with versioned names can use longer cache lifetimes because a new file name identifies new content. Frequently updated release notes need shorter freshness or a reliable invalidation process. Personalized pages should generally avoid shared caching unless the design explicitly isolates every user-specific variation and has been reviewed for privacy.

### Invalidation and signed delivery

An invalidation request removes or expires cached content matching a specified path pattern. It is useful when an object must be refreshed before its normal freshness period ends, but it adds operational work and does not replace a sound versioning strategy. A broad invalidation can affect many objects and produce a surge of origin fetches as users request them again. Narrow the invalidation to the changed path and watch origin load after it runs.

Signed URLs provide time-limited authorization to access content through Cloud CDN when the configuration supports signed requests. The signature is a bearer credential: anyone who obtains the URL may be able to use it until it expires or is otherwise rejected. Avoid publishing signed URLs in public pages, logs, analytics, or long-lived support tickets. Use an appropriate expiration and protect the signing key. Signed delivery authorizes access to content; it is not encryption by itself, and HTTPS remains important for protecting the request in transit.

| Content pattern | Origin direction | Cache approach |
|---|---|---|
| Public versioned images | Cloud Storage backend bucket | Long freshness can fit immutable names |
| Public release notes | Backend bucket or service | Shorter freshness or targeted invalidation |
| Dynamic public API | Supported backend service | Cache only explicit safe responses |
| Personalized account response | Application backend | Avoid shared cache unless isolation is proven |
| Restricted download | Supported origin with signed delivery | Protect URL and signing material, set limited validity |

### External backends

Some Cloud CDN designs support external backends through an internet network endpoint group and an appropriate load-balancing configuration. This can help place a cache in front of an origin hosted outside Google Cloud. Verify the supported load-balancer scope, protocol, and backend requirements before committing to this architecture. The external origin must be reachable and secured. Consider certificate validation, origin authentication, firewall exposure, and the behavior during origin failure.

External backends introduce operational ownership across providers. A cache can hide origin errors until objects expire, and an origin can be healthy while stale content continues to be served. Monitor both cache behavior and origin health. Keep a documented process for invalidation, certificate rotation, and origin migration. Do not assume a CDN configuration will repair incorrect DNS or an unavailable external origin.

## How it works in practice

For the publisher, place immutable images in a Cloud Storage bucket and expose them through a backend bucket associated with the selected load balancer. Use versioned object names such as `product-42-v3.webp`, so a content replacement creates a new cache key. For release notes, use a separate path and a shorter freshness policy or targeted invalidation after publication.

Before enabling caching, test representative responses. Inspect headers for public images, release notes, and authenticated account endpoints. Confirm that account responses carry appropriate private or no-store semantics and are not routed through a cache configuration that could share them. Compare cache hit behavior on a repeated request. Confirm that query parameters affect output only when they should affect the cache key.

When a release note changes unexpectedly, first confirm the origin object is correct. Then check response metadata and the request path. If users still receive stale content, issue a narrow invalidation for that exact path and observe origin request volume. For immutable image corrections, publish a new versioned object and update the page reference. This avoids invalidating every object and lets old copies expire naturally.

For a restricted download, generate a signed URL with a short validity appropriate to the workflow. Deliver it through an authenticated application and avoid logging the full query string where possible. If the link is exposed, rotate or revoke the relevant signing configuration according to the documented procedure. Test both a valid request and an expired or altered URL before relying on the control.

:::warning Common pitfalls
- Caching a personalized response as public. Classify content and inspect headers before enabling shared caching.
- Using a long TTL for mutable content without an update plan. Version files or use targeted invalidation.
- Invalidating a broad wildcard after every change. Narrow the path to limit origin load.
- Ignoring query parameters that change the representation. Align cache-key behavior with application semantics.
- Treating a signed URL as a secret that cannot leak. Limit validity and protect it as a bearer credential.
:::

:::predict An image varies by a size query parameter, while account responses are personalized. Which cache decision is needed before rollout?
Preserve the size parameter in the image cache key when it changes the representation, and keep personalized responses out of shared caching unless isolation is proven. These are separate content classes.
:::

:::exam-lens Exam focus
- Choose a backend bucket or backend service based on origin type.
- Determine which content is safe for shared caching.
- Use invalidation and object versioning for changed content.
- Recognize signed URL authorization and exposure risks.
- Identify external backend requirements and monitoring needs.
:::

## Summary

- Cloud CDN caches eligible content at edge locations and still depends on a valid origin.
- Backend buckets fit Cloud Storage content; backend services fit supported serving endpoints.
- Cache keys and freshness must match how the application varies content.
- Targeted invalidation is useful but can increase origin requests.
- Signed URLs grant time-bound access and must be protected as credentials.
