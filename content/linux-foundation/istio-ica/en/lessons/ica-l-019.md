---
id: ica-l-019
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-6
lang: en
title: Bound request time and retry behavior
summary: Set request deadlines and bounded retries so a slow dependency does not consume
  caller capacity indefinitely.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/request-timeouts/
  title: Request Timeouts
  checked: '2026-12-13'
  expect:
  - request timeout is disabled
  - 'timeout: 0.5s'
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
A regional payment platform reports that checkout requests sometimes remain open for several seconds when its tax service is slow. The application already has a caller deadline, but calls from one service to another have no mesh-level bound. The on-call team needs to limit waiting and retry only a small number of transient failures without multiplying load during an incident.
:::

## What you need to know

### A timeout bounds one routed request

An HTTP timeout in a `VirtualService` sets the maximum time the proxy waits for the routed request to complete. Istio's documented default for this route timeout is disabled. A timeout is therefore a policy choice, not a universal value that appears automatically because a workload joined the mesh. The configured value should fit the caller's end-to-end budget and the service's legitimate processing time.

A timeout does not make a slow backend faster. It stops waiting at the configured boundary and returns a failure to the caller. That can release a caller worker and prevent queues from growing without bound. The application must still handle the resulting error, and operators should distinguish a deliberate deadline from a connection failure or an upstream 5xx response.

Timeouts compose across a call chain. Suppose a browser request has a two-second overall budget, the API calls pricing, and pricing calls inventory. If every hop is allowed to wait for two seconds, the nested work cannot finish within the browser's budget. Use shorter downstream limits and leave time for the caller to handle errors. The service's own timeout can be more restrictive than the proxy timeout. The Istio task demonstrates this interaction: an application-level retry can cause the caller to make more than one attempt, so the observed page delay can exceed a single configured route timeout.

### Retries repeat work and consume budget

A retry asks the destination to process an attempt again after a selected failure. It can help with transient network errors or a short-lived unavailable endpoint. It can also duplicate load. If a service receives 100 incoming requests and each call is attempted four times, the dependency may see as many as 400 attempts for that wave. Retries at several layers compound: a gateway, service proxy, and application can each repeat a call.

Keep retry count bounded and align it with the request deadline. A retry policy should specify which failures qualify, how many attempts are allowed, and how long the caller can wait. A retry is not appropriate for every operation. A payment submission may have side effects, so the application needs idempotency protection before repeating it. A read-only catalog lookup is usually easier to retry safely, but it can still overload a degraded service.

Istio routing configuration is attached to a host and route. The route match should be narrow enough to affect the intended traffic, and the destination should identify the correct service or subset. Before changing retry behavior, confirm whether the application already retries. The proxy cannot know whether an operation is semantically safe to repeat.

### Deadlines and retries are different controls

A timeout limits how long the client side waits for a request. A retry policy determines whether another attempt is made after an eligible failure. Neither one provides a capacity limit for the backend. Connection pool limits and outlier detection address related but separate failure modes. A complete resilience design chooses controls according to the symptom rather than applying every feature to every service.

For example, a short deadline addresses a request that hangs too long. A bounded retry can address a brief transient failure. A connection pool limit can prevent a single caller from opening an excessive number of simultaneous connections. Outlier detection can stop selecting an endpoint that repeatedly returns failures. These mechanisms should be tested together because a retry can turn one timeout into several sequential waits.

The caller's deadline is the outer constraint. If a route timeout is one second and three attempts can each consume almost one second, the overall operation may exceed a two-second caller budget. Account for backoff and proxy behavior when selecting values. Do not copy sample durations blindly into a production workload. Measure normal latency, tail latency, and the time callers can tolerate.

### Make failure visible

A timeout response should be observable in application metrics and proxy telemetry. Record the route, destination, response code, and duration. Compare client-side and server-side traces to locate where time was spent. If calls time out while the backend reports fast responses, investigate routing, network, or response handling rather than increasing the timeout immediately.

Use a controlled test in a nonproduction namespace. Add a known delay to a test dependency, apply the timeout, and verify that the caller receives an error within the expected budget. Then test a transient failure and confirm that the attempt count stays within policy. Remove fault injection and temporary routing configuration after the exercise. Production testing should use an approved change window and an explicit rollback plan.

## How it works in practice

A team routes `invoice-api` traffic to a stable service subset. The billing dependency normally completes within 300 ms, while its supported peak can reach 700 ms. The caller has a 1.5-second budget. The route timeout is set to 900 ms, leaving time for caller error handling. A retry is limited to one additional attempt for eligible failures and must fit inside the remaining budget. The exact retry fields depend on the API and failure policy chosen by the team, so this example shows the timeout alone rather than implying that one retry configuration fits all operations.

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: invoice-api
  namespace: commerce
spec:
  hosts:
  - invoice-api
  http:
  - route:
    - destination:
        host: invoice-api
        subset: stable
    timeout: 900ms
```

Apply the object through the normal reviewed deployment path, then inspect it and exercise a test request. Use `kubectl get virtualservice invoice-api -n commerce -o yaml` to confirm that the intended namespace and host match. Use traces and access logs to verify elapsed time and destination. Do not infer success solely from the object being accepted by the API server: a route can exist and still fail to match the request.

| Control | Primary effect | Operational question |
|---|---|---|
| Route timeout | Bounds waiting for a routed request | How long may this caller wait for this route? |
| Retry policy | Allows another attempt after selected failures | Is repeating this operation safe and affordable? |
| Connection pool | Limits concurrent connections or pending work | Can one caller overwhelm endpoint capacity? |
| Outlier detection | Temporarily ejects unhealthy endpoints | Is one endpoint repeatedly failing while peers work? |

:::warning Common pitfalls
- Setting the timeout higher than the caller's deadline wastes capacity. Start from the end-to-end budget and reserve time for error handling.
- Retrying a non-idempotent write can create duplicate effects. Require idempotency keys or application safeguards before enabling repetition.
- Applying retries at every layer multiplies attempts. Inventory application, gateway, and mesh retry behavior before changing one layer.
- Treating a timeout as proof that the backend is slow hides routing and network faults. Compare proxy timing with server traces and health signals.
- Copying a tutorial's duration ignores workload latency. Measure a representative baseline and test tail behavior under a controlled change.
:::

:::predict A route timeout is 800 ms, the application deadline is 600 ms, and logs show two backend attempts totaling about 1.1 seconds. Which deadline behavior needs correction first?
Align the caller’s overall deadline and retry budget with the downstream route budget, then verify whether retries are configured by the application, the mesh, or both. The 800 ms route limit cannot make a 600 ms caller wait longer, and two attempts indicate that retry behavior contributes to the total. Preserve enough budget for response handling and test an idempotent request before rollout.
:::

:::exam-lens Exam focus
- Distinguish a request timeout from a retry policy and a connection limit.
- Identify the route-level setting that bounds HTTP request waiting.
- Explain why the default route timeout should not be assumed to provide a finite deadline.
- Evaluate whether retrying a request is safe and whether the attempts fit the caller's budget.
- Predict how application retries can affect the total observed response time.
:::

## Summary

- A route timeout bounds how long the proxy waits for an HTTP request.
- Istio documents the route timeout as disabled by default.
- Retries can help transient failures but add work to a struggling dependency.
- Set downstream limits within the caller's overall deadline.
- Confirm application retry behavior and operation idempotency before adding mesh retries.
- Validate that a route matches the intended host and traffic before relying on its policy.
