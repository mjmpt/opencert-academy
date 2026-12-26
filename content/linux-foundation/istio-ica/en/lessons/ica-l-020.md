---
id: ica-l-020
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-6
lang: en
title: Protect endpoints with circuit breaking and outlier detection
summary: Limit connection and request pressure, then eject endpoints that repeatedly
  fail so traffic can use healthier peers.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/circuit-breaking/
  title: Circuit Breaking
  checked: '2026-12-13'
  expect:
  - connectionPool
  - consecutive5xxErrors
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic Management
  checked: '2026-12-13'
  expect:
  - VirtualService
  - routing rules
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
A logistics company sees its package lookup service become unresponsive during a carrier outage. The service has several replicas, but one replica continues returning errors and callers keep sending it traffic. A capacity review also finds that a burst of concurrent requests can create more upstream work than the service can handle. The platform team needs to cap pressure and temporarily avoid endpoints that show repeated failures.
:::

## What you need to know

### Circuit breaking sets client-side limits

In Istio, a `DestinationRule` carries traffic policies for calls to a destination. Its connection pool settings control aspects of connections and outstanding requests. These settings are enforced by the proxy making the call. They do not resize the Kubernetes deployment or configure a backend's own worker pool. A limit can protect a service from a caller that creates too much concurrent work, while also causing excess requests to fail quickly rather than queue without bound.

The HTTP connection pool can constrain pending requests and requests per connection. TCP settings can constrain connection counts. The exact fields apply to the protocol and traffic path involved. A low limit may be useful for a fragile dependency, but an arbitrarily low value can reject legitimate bursts and reduce throughput. Set thresholds from measured capacity and expected concurrency, then test overload behavior.

Circuit breaking is not a single global switch that automatically knows a service is unhealthy. It is a set of client-side thresholds. The example in the Istio task configures a `DestinationRule` with `maxConnections`, `http1MaxPendingRequests`, and `maxRequestsPerConnection`. When the test client exceeds those limits, the proxy reports failures for excess work. That behavior is protective only if the caller handles the response and operators can observe it.

### Outlier detection ejects failing endpoints

Outlier detection evaluates host-level failures and can remove an endpoint from load balancing for a period. A policy can define a consecutive error threshold, an analysis interval, an ejection duration, and a maximum ejection percentage. The `DestinationRule` example uses `consecutive5xxErrors`, `interval`, `baseEjectionTime`, and `maxEjectionPercent`. Tune these values to reflect how quickly the service can recover and how many endpoints are available.

Ejection has a tradeoff. If only one endpoint exists, ejecting it may leave no healthy destination. If many endpoints are healthy, removing one failing host can preserve service for callers. A high threshold delays action but avoids reacting to isolated failures. A low threshold responds quickly but can eject an endpoint for a brief or unrelated issue. Confirm that the observed response codes really indicate endpoint health problems.

Outlier detection does not repair a pod, roll it back, or guarantee that another region is available. It changes endpoint selection within the configured traffic policy. Kubernetes readiness, application health checks, and operational remediation remain relevant. If the deployment has no healthy endpoints, the mesh cannot create capacity.

### Failover requires a valid alternate destination

Locality load balancing and failover can direct traffic toward other localities when configured conditions are met. This requires endpoints in the alternate locality and a routing and policy design that makes them eligible. A failover rule is not a substitute for capacity planning. If the remote locality is already near saturation, automatic diversion may spread the outage instead of containing it.

Before enabling failover, establish which locality is preferred, what failure signal triggers the shift, and whether cross-region latency is acceptable. Validate service discovery and endpoint locality labels. Monitor both the original and alternate locality after a test. When the primary recovers, confirm how traffic returns and whether the recovery pattern can cause flapping.

### Separate endpoint health from overload

A connection pool limit addresses pressure from a particular client proxy. Outlier detection addresses endpoint behavior based on observed failures. A timeout bounds waiting for a request, while a retry may add another attempt. Combining them without a model can create surprising results: a retry can increase concurrency, a low pending limit can produce fast local failures, and repeated failures can trigger ejection.

Use the symptom to choose the first control. If pending requests grow while endpoints are healthy, capacity and pool settings deserve review. If one endpoint returns repeated 5xx responses while peers succeed, outlier detection may help. If every endpoint is slow, ejecting them one at a time will not solve the shared bottleneck. If the caller waits too long, set a bounded timeout. In all cases, retain enough telemetry to tell a local proxy rejection from a remote service response.

## How it works in practice

The package lookup team has three replicas. During a test, one replica is configured to return 5xx responses while the other two remain healthy. The platform engineer applies a destination policy with conservative connection limits and an outlier threshold. This sample demonstrates the resource structure. Values such as one connection and one consecutive error are intentionally restrictive for a disposable test, not production recommendations.

```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: package-lookup
  namespace: logistics
spec:
  host: package-lookup.logistics.svc.cluster.local
  trafficPolicy:
    connectionPool:
      tcp:
        maxConnections: 20
      http:
        http1MaxPendingRequests: 40
        maxRequestsPerConnection: 100
    outlierDetection:
      consecutive5xxErrors: 5
      interval: 10s
      baseEjectionTime: 30s
      maxEjectionPercent: 50
```

The team first checks that the rule selects the correct service host and namespace. They then generate a controlled request load, confirm normal traffic succeeds, and introduce failure only in the isolated test replica. Proxy telemetry should show requests reaching the unhealthy endpoint and the later reduction in selections. Application metrics should show whether the remaining replicas can carry the load. After the trial, remove the induced failure and verify that the endpoint returns to service according to policy.

A failure test is not complete when the rule is accepted. Verify effective configuration and observe actual endpoint selection. If every request fails, check whether mTLS settings in the destination policy agree with the mesh security mode. Istio's circuit-breaking task explicitly warns that an incompatible TLS policy can produce 503 responses. Keep troubleshooting evidence so a policy mismatch is not mistaken for an application outage.

| Mechanism | Scope of action | Typical evidence |
|---|---|---|
| Connection pool threshold | Limits work from a client proxy to a destination | Local overflow or connection limit signals |
| Outlier detection | Ejects an endpoint after configured failures | Endpoint ejection and changed host selection |
| Timeout | Ends waiting for a routed request | Request duration near configured deadline |
| Locality failover | Shifts eligible traffic between localities | Traffic distribution changes by locality |

```oca-lab
{
  "id": "istio-ica-020-endpoint-pressure",
  "type": "branch",
  "title": "Separate overload from endpoint failure",
  "prompt": "A three-replica service has intermittent errors. Use telemetry to choose a control that matches the observed failure.",
  "start": "telemetry",
  "nodes": {
    "telemetry": {
      "prompt": "One of three replicas returns repeated 5xx responses. Pending counts are low and the other replicas succeed. Which signal should guide the response?",
      "choices": [
        {
          "label": "Validate host-level errors and peer capacity, then consider conservative outlier detection.",
          "verdict": "best",
          "outcome": "You can assess whether two peers could carry the load.",
          "explain": "Isolated host errors with low pending counts fit endpoint health more closely than client pressure. Verify the 5xx source and surviving peer capacity before tuning ejection.",
          "next": "policy"
        },
        {
          "label": "Set every caller connection limit near zero.",
          "verdict": "avoid",
          "outcome": "Healthy replicas also lose incoming work.",
          "explain": "A near-zero global connection limit rejects traffic to healthy peers and does not selectively avoid the failing endpoint."
        }
      ]
    },
    "policy": {
      "prompt": "In a later burst all replicas remain healthy, but caller proxies report local overflow across destinations. Which setting warrants investigation?",
      "choices": [
        {
          "label": "Increase ejection percentage to remove more endpoints.",
          "verdict": "avoid",
          "outcome": "Fewer endpoints remain to absorb the burst.",
          "explain": "More ejection reduces available capacity during a broad overflow symptom and can turn partial degradation into total unavailability."
        },
        {
          "label": "Review caller connection pool thresholds and correlate local overflow with application capacity.",
          "verdict": "best",
          "outcome": "You can locate a saturated pool before changing limits.",
          "explain": "Local overflow across endpoints indicates caller-side limits or shared demand. Compare effective connection pool policy with service capacity and overflow counters."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a low pool threshold as added backend capacity confuses caller-side protection with service scaling. Measure concurrency and choose values that preserve useful throughput.
- Setting an error threshold too low can eject an endpoint after a transient event. Compare error patterns across hosts and test the policy before rollout.
- Setting `maxEjectionPercent` without considering replica count can remove too much capacity. Calculate the surviving endpoint count under the policy.
- Expecting outlier detection to fix an all-replica outage mistakes selection control for repair. Restore healthy endpoints or application capacity.
- Enabling locality failover without checking alternate capacity can move the overload elsewhere. Exercise the failover path and watch both localities.
- Reading every 503 as an upstream application response misses local proxy rejection and policy incompatibility. Correlate proxy and service telemetry, including TLS policy.
:::

:::predict One endpoint reports repeated 5xx responses while two peers remain healthy; all three show low CPU and connection counts. Should the team lower the destination connection limit to address this evidence?
No. The evidence points to host-specific failures rather than caller pressure, so inspect the failing endpoint and consider a measured outlier detection policy while confirming peer capacity. Lowering a connection limit affects traffic pressure from the client proxy and may reject healthy requests without fixing the endpoint. Verify the source of the 5xx responses and monitor ejection and recovery.
:::

:::exam-lens Exam focus
- Identify connection pool settings and outlier detection under a `DestinationRule` traffic policy.
- Explain how consecutive errors, interval, ejection duration, and maximum ejection percentage affect host selection.
- Distinguish endpoint ejection from application repair and workload scaling.
- Choose between a timeout, retry, connection limit, and outlier detection based on the failure symptom.
- Evaluate whether failover has eligible endpoints and enough capacity in the alternate locality.
:::

## Summary

- Circuit-breaking thresholds limit work from a client proxy to a destination.
- Outlier detection can temporarily remove repeatedly failing endpoints from selection.
- The policy acts on traffic behavior, not on pod health or replica count.
- Thresholds that are too strict can remove useful capacity or reject valid bursts.
- Failover needs healthy, reachable, and adequately sized alternate endpoints.
- Validate effective behavior with controlled traffic and correlated proxy and application telemetry.
