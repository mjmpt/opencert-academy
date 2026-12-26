---
id: ica-l-014
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-3
lang: en
title: Bound and protect upstream services with destination policies
summary: Use DestinationRule connection pools, load balancing, and outlier detection
  to manage upstream behavior.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/networking/destination-rule/
  title: DestinationRule reference (Istio)
  checked: '2026-12-13'
  expect:
  - outlier detection
- url: https://istio.io/latest/docs/tasks/traffic-management/circuit-breaking/
  title: Circuit breaking task (Istio)
  checked: '2026-12-13'
  expect:
  - maxConnections
  - if you exceed more than one connection and request concurrently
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
A billing platform sees bursts of requests after a nightly invoice batch starts. The `ledger` service becomes saturated, and callers report intermittent errors. The service owner asks the mesh team to limit upstream pressure and remove persistently failing endpoints from rotation. The team must choose DestinationRule controls that address capacity without mistaking local load shedding for a repair of the application.
:::

## What you need to know

### Connection pools constrain upstream pressure

A DestinationRule can configure connection pool settings for traffic to a service. TCP settings include connection limits and connection establishment behavior. HTTP settings can control pending requests and requests per connection. These values affect traffic from the proxy toward the upstream service. They are not Kubernetes replica counts and do not directly set an application thread pool size.

When a pool limit is reached, the proxy may reject or fail work rather than allowing unlimited pressure to reach an overloaded dependency. This can protect a service, but it transfers the symptom to callers. Select limits from observed capacity, concurrency, latency objectives, and retry behavior. A low cap can cause errors during normal traffic. A high cap may fail to protect the service. Start with measurements and change one policy at a time.

Connection pool limits and circuit breaking terminology can be confusing. In Istio configuration, the pool settings are commonly used to constrain connections and requests, while outlier detection handles endpoint ejection based on observed failures. Together they limit pressure and avoid repeatedly sending traffic to an endpoint that is failing. They do not guarantee recovery or replace application health checks.

### Load balancing and endpoint eligibility

Load balancing selects among eligible endpoints for a destination. Istio documents least-request as the default balancing behavior in its traffic management concepts, and supports other algorithms such as round robin, random, weighted, and consistent hash variants. A DestinationRule can choose a supported algorithm for a service or subset. The algorithm cannot select a pod that is absent from the endpoint pool, nor can it fix an incorrect Kubernetes Service selector.

Outlier detection is different from load balancing. It observes configured failure conditions and ejects unhealthy hosts from the load balancing pool for a period. If too many endpoints become unavailable, remaining endpoints receive more load. Configure ejection with the expected number of replicas and the failure pattern in mind. A threshold of one error may be suitable for a small controlled demonstration, but in production a transient network blip should not necessarily remove a healthy endpoint.

### Scope and layered settings

The policy host must resolve to the intended service. A DestinationRule can set service-wide traffic policy, per-subset policy, and per-port settings. A subset override is useful when a canary has a different capacity profile. A port policy is useful when one protocol endpoint needs a distinct limit. Port-level fields have override semantics, so an incomplete override can unexpectedly omit parent behavior. Review the rendered configuration after applying changes.

Retries and timeouts are often configured on routing resources, while connection pool and outlier settings are configured in destination policy. These controls interact. Retries can increase offered load exactly when a backend is failing. A short timeout can generate more retries; a tight connection pool can cause those attempts to fail sooner. Review the combined behavior in the VirtualService and DestinationRule instead of tuning each object in isolation.

| Control | Primary purpose | Operational signal to watch |
|---|---|---|
| Load balancer | Distribute requests among eligible hosts | Uneven request counts or latency |
| Connection pool | Bound connections and queued or concurrent work | Pool overflow, pending requests, upstream saturation |
| Outlier detection | Temporarily eject hosts meeting failure criteria | Ejection events and remaining healthy capacity |
| Route timeout | Stop waiting beyond an allowed duration | Timeout rate and end-to-end latency |
| Retry policy | Retry selected failed attempts | Attempt count and amplified backend load |

## How it works in practice

The billing team has four ledger pods and measured that each pod is stable under the expected per-proxy connection share. The example uses a service-wide pool limit and outlier detection. Values shown are a starting point for the scenario, not universal production recommendations. Istio's task guide also notes that when mutual TLS is enabled, the DestinationRule must include the appropriate TLS traffic policy before applying the example, or requests can fail with 503 responses.

```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: ledger
  namespace: finance
spec:
  host: ledger.finance.svc.cluster.local
  trafficPolicy:
    connectionPool:
      tcp:
        maxConnections: 80
      http:
        http1MaxPendingRequests: 60
        maxRequestsPerConnection: 100
    outlierDetection:
      consecutive5xxErrors: 5
      interval: 30s
      baseEjectionTime: 2m
      maxEjectionPercent: 50
```

Before applying, confirm that the service actually uses HTTP for the relevant port and that the configured fields apply to the traffic protocol. Check current replica count, normal peak concurrency, per-proxy traffic distribution, and the application's own limits. If the service uses mutual TLS, preserve the mesh TLS mode in the destination policy. A policy that changes TLS unexpectedly can create connection failures unrelated to pool sizing.

Apply the change in a controlled environment and observe a representative load. Watch request rate, latency percentiles, upstream connection failures, pending requests, 5xx responses, and outlier ejection events. Increase traffic gradually. If errors begin as the pending request limit is reached while endpoints remain healthy, the pool may be too tight or callers may be producing bursts. If one endpoint repeatedly returns 5xx and ejection occurs, investigate its application logs and readiness state. The policy reduces repeated selection of that endpoint; it does not repair it.

For a candidate release with a smaller capacity profile, attach the same kind of connection policy to a named subset. Then ensure the route directs the intended cohort to that subset. Avoid copying a service-wide value blindly: a subset serving only a small portion of traffic may need different limits, but only measurements can establish safe numbers. Keep the route and destination rule in the same reviewed change when one depends on the other.

Use a staged operational check:

1. Validate the YAML and confirm the API server accepted the resource.
2. Verify service endpoints and the policy's host and namespace.
3. Inspect the active proxy cluster and endpoint configuration.
4. Generate controlled traffic at known concurrency and rate.
5. Compare failure and latency signals with the baseline.
6. Roll back or revise one threshold if the change moves failures earlier without protecting the upstream.

The test should include recovery behavior. Once an endpoint stops failing, verify it returns to service according to the configured ejection behavior. Also watch the percentage of endpoints ejected. If a small service loses half its capacity, the surviving pods can become overloaded and trigger more errors. A protection policy must preserve sufficient healthy capacity under the failure scenario the team expects.

:::predict After a ledger connection-pool change, upstream 503s rise exactly when pending requests hit the configured ceiling; all four endpoints remain ready and logs show no repeated endpoint-specific 5xx pattern. Should the team increase outlier ejection aggressiveness?
No. The evidence points to pool overflow under burst concurrency, not a persistently failing endpoint. Compare offered load, queue limits, retry amplification, and per-proxy capacity with the baseline, then adjust the pool or caller behavior in a controlled change. Outlier detection addresses endpoints that meet configured failure conditions. More aggressive ejection could reduce the healthy endpoint pool and increase pressure on the remaining pods.
:::

:::warning Common pitfalls
- **Treating a pool limit as added backend capacity.** It only constrains proxy-to-upstream behavior; scale or repair the application when capacity is insufficient.
- **Setting aggressive ejection thresholds from a single test failure.** Correlate ejection with sustained failure and enough endpoint capacity.
- **Ignoring retries when tuning pools.** Retries add work during failure and can increase saturation.
- **Changing TLS while adjusting capacity.** Preserve the required TLS mode or connection failures may obscure the actual pool behavior.
- **Assuming successful object creation proves proxy activation.** Check the active cluster and endpoint configuration on the data plane.
:::

:::exam-lens Exam focus
- Identify connection-pool fields as upstream volume controls.
- Distinguish load balancing from endpoint ejection through outlier detection.
- Explain why ejection can shift load to the remaining endpoints.
- Recognize the interaction between retries, timeouts, and pool limits.
- Select service, subset, or port scope to match the affected traffic.
:::

## Summary

- DestinationRule controls upstream traffic policy after route selection.
- Connection pools constrain proxy connections and pending work.
- Outlier detection removes endpoints that meet configured failure conditions.
- Pool and ejection settings should reflect measured capacity and failure patterns.
- Verify policy delivery and recovery behavior at the proxy and application layers.
