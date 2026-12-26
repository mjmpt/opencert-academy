---
id: gcpnet-l-019
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-3.2
lang: en
title: Connect Cloud CDN to external origins
summary: Select external CDN origins and manage origin security, cache refresh, and access controls.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/cdn/docs/setting-up-cdn-with-bucket
  title: Set up Cloud CDN with a backend bucket
  checked: '2026-12-13'
  expect:
  - backend bucket
  - Cloud Storage bucket
- url: https://cloud.google.com/cdn/docs/overview
  title: Cloud CDN overview
  checked: '2026-12-13'
  expect:
  - external backend
  - cache invalidation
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
A software company hosts a public documentation site in Google Cloud, but a partner serves a large catalog of downloadable assets from an external HTTPS origin. The network team wants Cloud CDN in front of both sources, without exposing the partner origin as an unrestricted public service. The change plan must account for supported backend types, origin reachability, stale objects, and a safe cutover.
:::

## What you need to know

### Match the origin to its backend representation

Cloud CDN is enabled as part of a load-balancing path. A backend bucket connects supported Cloud Storage content, while a backend service represents supported compute or endpoint backends. External origins can be represented with an internet network endpoint group when the selected load-balancer configuration supports that arrangement. Confirm the current feature and scope requirements before creating resources. An external origin is not simply a DNS name pasted into any backend field.

Keep distinct origins separate when their ownership, security, or cache behavior differs. The documentation bucket can use a backend bucket and object metadata. The partner catalog can use a backend service associated with the external endpoint. Separate backends make it easier to observe errors and change cache policy without affecting unrelated content. They also clarify which team owns origin certificates, availability, and application responses.

### Protect the origin path

The CDN frontend and the origin have separate network and trust boundaries. Confirm that the external hostname resolves correctly from the service path, that the origin accepts the expected protocol, and that certificate validation and host handling match the configuration. If the origin is meant to accept requests only from the CDN, use an origin protection design supported by the service and validate it with the partner. Do not rely on obscurity of the hostname as access control.

An origin can be publicly reachable while the cached copy remains available. That can conceal an origin outage until a cache miss occurs or an object expires. Monitor origin response codes and latency as well as cache hit ratio. A low hit ratio may indicate low demand, a fragmented cache key, bypass behavior, or content whose headers prevent caching. A high hit ratio does not prove that recently changed content is correct.

### Cache keys, freshness, and external behavior

The cache key determines whether two requests can share an object. Host, path, and selected request parameters can matter. If the partner returns different content based on a query parameter, ensure that the configured key preserves the distinction. If tracking parameters do not change the response, including every variation can reduce cache reuse. Make this decision with the origin owner because the CDN cannot infer application semantics.

Cache freshness should reflect how the content changes. Versioned downloads can use longer-lived caching because a new version uses a new path. Mutable catalogs may need shorter freshness or a targeted invalidation after publication. Cache-Control headers and configured cache mode interact, so verify effective behavior with actual responses. Do not assume a browser cache result demonstrates the CDN's cache state.

Invalidation requests target cached paths. Use them when content needs to change before normal expiration, and keep the path narrow. A broad invalidation can cause many cache misses and send a burst of requests to the external partner. Coordinate with that owner and monitor origin capacity after invalidation. For frequent updates, versioned object names are often operationally simpler than repeating wide invalidations.

### Signed URLs and restricted content

Signed URLs provide time-limited access to content through Cloud CDN when correctly configured. Treat the URL as a bearer credential because anyone who obtains a valid URL may be able to use it. Set an expiration that fits the workflow, protect signing keys, and avoid recording full query strings in public analytics or routine logs. A signature controls authorization; HTTPS protects the request in transit. Neither makes a link safe to publish broadly.

A signed URL also does not automatically make every cache policy appropriate. Confirm how the selected configuration handles signed requests and cached objects. Test valid, expired, and modified signatures. Establish what happens when a key is rotated and how clients receive replacement links. For sensitive downloads, the application and security team should agree on retention and audit requirements before rollout.

| Origin or access pattern | Integration direction | Operational check |
|---|---|---|
| Static objects in Cloud Storage | Backend bucket | Object metadata and path behavior |
| External HTTPS service | Supported external endpoint backend | Reachability, TLS, host, and origin capacity |
| Frequently updated public files | Supported origin with shorter freshness or invalidation | Narrow refresh and cache observation |
| Restricted download | Signed delivery where supported | URL exposure, expiration, and key rotation |

## How it works in practice

Start with an origin inventory. Record each hostname, owner, protocol, expected response, update frequency, and whether content is public. Map the documentation bucket to a backend bucket. Map the partner service to a supported external endpoint arrangement, and verify that the partner can handle cache misses and invalidation events. Keep the two origin paths distinct in the URL map so a change to downloads cannot reroute documentation requests.

Before enabling the external path, test direct origin behavior under the agreed security policy. Confirm hostname resolution, TLS certificate validity, response headers, and expected cache key variations. Then route a test hostname or narrow path through the load balancer. Compare the first response with a repeated request. Inspect cache status indicators and backend logs to confirm whether the CDN served a cached response or contacted the origin.

For a content correction, publish a versioned object when possible. If the public URL must remain unchanged, confirm the new origin response, issue a narrow invalidation for that object, and monitor partner request volume. Do not invalidate the entire download tree unless the whole tree is wrong and origin capacity is approved for the resulting misses.

For restricted files, deliver signed URLs only after the user is authorized. Use a short validity period consistent with the download process, test expiration, and ensure the signing key is not embedded in client code. During key rotation, follow the documented overlap and revocation behavior so valid users are not surprised and exposed links stop working as intended.

```oca-lab
{
  "id": "gcpnet-l-019-cdn-origin-refresh",
  "type": "branch",
  "title": "Refresh the changed external object",
  "prompt": "Use the supplied operational evidence to select and verify a safe administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The partner origin serves the new object directly, but the unchanged CDN path returns the old version. What should happen?",
      "choices": [
        {
          "label": "Replace the backend configuration.",
          "verdict": "avoid",
          "outcome": "A working origin connection is put at risk.",
          "explain": "The backend already reaches the origin; this adds unrelated change risk."
        },
        {
          "label": "Issue a narrow invalidation for that object path and monitor origin request volume.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Only the stale object needs a fresh origin fetch.",
          "explain": "Origin publication is confirmed and the stale response points to cached content."
        }
      ]
    },
    "resolution": {
      "prompt": "After invalidation, what evidence confirms the fix?",
      "choices": [
        {
          "label": "Request the path again, verify the expected object and cache behavior, and observe origin load.",
          "verdict": "best",
          "outcome": "The operator checks both the returned version and origin demand.",
          "explain": "This validates content and checks the miss burst against partner capacity."
        },
        {
          "label": "Invalidate the entire catalog without monitoring.",
          "verdict": "avoid",
          "outcome": "Unrelated cache misses can overload the partner origin.",
          "explain": "A broad invalidation can create avoidable origin load."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google LLC."
}
```

:::warning Common pitfalls
- Editing DNS to fix a path-routing problem. DNS does not inspect HTTP paths.
- Sending a canary to all hosts instead of the intended matcher. Scope the rule explicitly.
- Assuming weighted routing guarantees an exact user percentage. Validate actual distribution and documented semantics.
- Leaving fallback behavior implicit. Define and test unmatched host and path outcomes.
- Trusting arbitrary forwarded headers. Establish which proxy sets trusted headers and validate identity in the application.
:::

:::predict The external origin returns the new file, but Cloud CDN serves the old object at the unchanged path. Which action fits this evidence?
Issue a narrow invalidation for the changed object path and monitor origin request volume. The direct origin response establishes successful publication; the stale CDN response points to cached content.
:::

:::exam-lens Exam focus
- Choose backend buckets, backend services, or supported external endpoint configurations for an origin.
- Protect external origin reachability and monitor origin health as well as cache behavior.
- Select invalidation or versioning for changed content.
- Explain signed URL exposure and expiration controls.
:::

## Summary

- Cloud CDN depends on a supported load-balancing backend and a reachable origin.
- Keep origins with different owners and cache behavior operationally separate.
- Verify cache keys and freshness against how content changes.
- Use narrow invalidations or versioned paths to refresh objects.
- Protect signed URLs and signing keys as access credentials.
