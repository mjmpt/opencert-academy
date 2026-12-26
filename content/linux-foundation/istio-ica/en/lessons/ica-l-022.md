---
id: ica-l-022
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-7
lang: en
title: Run and evaluate a controlled fault exercise
summary: Plan, observe, and clean up a narrow fault injection test without confusing
  it with traffic shifting.
origin: ai-draft
sources:
- url: https://istio.io/v1.26/docs/tasks/traffic-management/fault-injection/
  title: Fault Injection (Istio v1.26)
  checked: '2026-12-13'
  expect:
  - delay
  - abort
- url: https://istio.io/v1.26/docs/reference/config/networking/virtual-service/
  title: VirtualService reference (Istio v1.26)
  checked: '2026-12-13'
  expect:
  - VirtualService
- url: https://istio.io/v1.26/docs/concepts/traffic-management/
  title: Traffic Management concepts (Istio v1.26)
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
A healthcare scheduling platform is replacing a legacy appointment service with a new API. The migration team has a staging route for internal test clients, but they have not verified how the booking workflow behaves when the API returns an error or responds slowly. They need a repeatable exercise that tests one operation and leaves normal search traffic untouched.
:::

## What you need to know

### Design the experiment before writing YAML

A useful fault exercise starts with a hypothesis. For example, “the booking client returns a recoverable message within its request deadline when the appointment API is slow.” That hypothesis names the client, the affected operation, and the behavior to observe. It also suggests the correct fault: a delay for a latency hypothesis, or an abort for an error handling hypothesis.

An experiment should identify the environment, request match, expected fault, observation window, stop condition, and cleanup. The rule must be narrow enough that unrelated operations remain unaffected. If a VirtualService has multiple HTTP routes, read the order from top to bottom. A broad earlier match may capture a request before the test-specific route can be selected. Confirm the effective configuration rather than assuming a manifest was accepted exactly as intended.

### Build a safe match

The match can use URI properties, headers, methods, and other supported request attributes. Prefer a criterion controlled by the test client, such as an internal header, and pair it with the specific URI or method when that reduces risk. The test marker must not be a secret or an authorization mechanism. It only selects traffic; separate security policy controls who may invoke the route.

Do not assume the header is preserved through every gateway or client library. Send a test request and verify that it reaches the intended route. Then send a control request without the marker. Check that the control does not receive injected behavior. If both requests are faulted, the match may be too broad, another rule may be active, or the requests may not differ as expected.

### Understand the failure path

For an HTTP delay, the proxy introduces waiting behavior for matched traffic. A long delay can cause the caller's own deadline to expire first. For an abort, the proxy returns the configured HTTP status. That response tests error handling, but it does not prove that the real backend generated that status. The outcome observed by the client can also be shaped by retries, route timeouts, circuit breaking, and application logic.

Keep one primary variable per exercise. If you change retry count, timeout, delay, and error status at once, an outcome cannot be attributed to one control. Start from a known baseline, record the effective route, inject one fault, observe the result, and then restore baseline behavior. Repeat with a second fault only after the first experiment is understood.

### Separate injection from rollout

Traffic shifting moves requests between service versions. Fault injection introduces a synthetic condition on a matched route. These solve different problems. A canary release asks whether a new version can serve selected traffic. A delay experiment asks whether a caller handles latency. You may combine them for a carefully designed test, but the result then depends on both routing and fault selection. For a first diagnostic, isolate one mechanism.

| Change | Primary purpose | What to verify |
|---|---|---|
| Header and URI match | Select the experiment cohort | Marked test request matches; control request does not |
| HTTP delay | Exercise latency handling | Client deadline, user response, and retry behavior |
| HTTP abort | Exercise error handling | Client response and recovery path for the selected status |
| Weighted route shift | Send traffic to service versions | Actual distribution and version-specific outcomes |

### Evaluate evidence and clean up

Measure outcomes at the caller and proxy layers. Caller observations show what a user workflow experiences. Proxy observations help confirm that the request entered the intended route and that Istio applied the configured fault. Backend logs can establish whether a request was forwarded, but an injected abort may terminate the path before the backend handles it.

Define a stop condition before running the test. Stop if unexpected requests are affected, error rates exceed the agreed bound, or test traffic reaches a production dependency. Afterward remove the fault configuration, reconcile the deployed resource, and send both marked and unmarked control requests. Keep the manifest revision and observations with the change record so another operator can reproduce the test.

## How it works in practice

The scheduling team wants to test `POST /appointments` with a controlled abort. Its staging client sends `x-test-run: booking-2026-12`. A route matches both the method and URI prefix, and then applies a five percent HTTP 503 abort to matched calls. The service host and namespace below are example names that must match the cluster's service registry.

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: appointments-resilience-check
  namespace: staging
spec:
  hosts:
  - appointments.staging.svc.cluster.local
  http:
  - match:
    - headers:
        x-test-run:
          exact: booking-2026-12
      method:
        exact: POST
      uri:
        prefix: /appointments
    fault:
      abort:
        percentage:
          value: 5
        httpStatus: 503
    route:
    - destination:
        host: appointments.staging.svc.cluster.local
        port:
          number: 8080
  - route:
    - destination:
        host: appointments.staging.svc.cluster.local
        port:
          number: 8080
```

Before applying, the operator confirms the manifest uses the intended API version and that the cluster serves this Istio resource. They inspect existing routes for the same host and confirm the test route precedes the catch-all route. After applying, they inspect the active configuration with the team's standard Istio diagnostic procedure. They submit test POST requests with the marker, then control requests without it. The team records client status, latency, request IDs, and route telemetry.

If the client retries a 503, the observed number of requests may exceed the number submitted by the test harness. The operator keeps request volume low and checks for duplicate appointment side effects. An abort can be useful for testing idempotency boundaries, but a synthetic test must not create real appointments or modify patient records. The test environment uses disposable records and a separate downstream integration.

Once the response handling is understood, the operator removes the fault configuration and verifies that the same request no longer receives the injected status. A review of the diff confirms that only the test resource changed. If test and baseline results differ unexpectedly, the team investigates route selection and client behavior before drawing conclusions about application resilience.

:::warning Common pitfalls
- **Testing a broad path unintentionally.** Match method, URI, and marker where practical, then prove a control request is unaffected.
- **Using a marker as access control.** Enforce caller permissions separately; headers only select routing behavior.
- **Changing several resilience settings together.** Isolate delay, abort, timeout, or retry changes to make results interpretable.
- **Ignoring side effects on retries.** Use synthetic data and verify whether repeated requests are safe.
- **Assuming the backend emitted the error.** Correlate client results with proxy and backend evidence.
- **Leaving an experiment active.** Remove it and run post-cleanup controls before closing the change.
:::

:::exam-lens Exam focus
- Choose delay when testing latency handling and abort when testing HTTP error handling.
- Reason about exact request matches, route ordering, and the unmatched control path.
- Separate fault injection from weighted traffic shifting.
- Account for retries, deadlines, and application side effects when interpreting results.
:::

:::predict The booking test is limited to staging. At 14:05, marked POST requests return 503, unmarked POST requests return 201, and GET search requests remain successful. Proxy telemetry records an abort for marked requests, while the appointment service has no corresponding request IDs. Is the API or the proxy generating the 503, and what should the operator verify before ending the exercise?
The proxy is injecting the configured abort for the marked POST cohort. Missing backend request IDs support a response generated before the application handled those calls, while successful unmarked POST and GET controls show the match is narrow. Confirm the active VirtualService and correlate a request ID across client and proxy telemetry. Remove the fault, repeat both controls, and record that marked requests return to the normal backend path. A 503 alone cannot distinguish an injected abort from an application response; the proxy event and absent backend trace resolve that ambiguity.
:::

## Summary

- State the hypothesis and stop condition before configuring a fault.
- Combine narrow request matches with a clear control request.
- An abort response is injected by the proxy and may not reach the backend.
- Keep one experimental variable at a time and inspect both client and proxy evidence.
- Restore baseline routing and verify cleanup before closing the test.
