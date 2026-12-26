---
id: ica-l-021
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-7
lang: en
title: Scope HTTP fault injection to a test cohort
summary: Use VirtualService matches, delays, aborts, and percentages to test a bounded
  set of requests.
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
A regional online retailer is preparing a new checkout service before a seasonal release. The service calls an inventory API, and a short inventory slowdown currently causes checkout requests to wait until their clients time out. The reliability team wants to measure the effect of a controlled delay and an upstream error on a test cohort before approving a fallback design.
:::

## What you need to know

### What fault injection tests

Fault injection deliberately changes selected requests so an operator can observe how callers behave when a dependency is slow or unavailable. Istio exposes HTTP fault injection through a `VirtualService`. The rule can add a delay, return an abort response, or configure both. A delay models latency. An abort models an immediate failure response. Neither repairs the application or changes the real destination service. They alter traffic handling in the proxy path for requests matching the rule.

This distinction matters during incident analysis. A simulated HTTP 503 is not evidence that the upstream returned 503. Check the `VirtualService`, request match, and proxy telemetry before opening a defect against the service. In a controlled exercise, record the test window, affected route, client identity, expected injected behavior, and cleanup owner. Avoid running a broad fault rule in production without a narrowly defined match and an approved rollback.

### Match scope and rule ordering

A `VirtualService` can match requests by properties such as URI, headers, method, or query parameters and then apply route behavior. Put test-specific criteria in the match so ordinary customer traffic does not receive the fault. The example uses a header named `x-chaos-test` with the value `enabled`; the client must send that header. The route destination remains the inventory service. Keep test headers unavailable to public clients or constrain the route by a trusted source policy where appropriate.

Fault configuration belongs to the HTTP route action. It is not a `DestinationRule` setting. A `DestinationRule` defines policies for traffic after routing, such as subsets and connection behavior. Use the `VirtualService` for request matching and fault behavior. This separation helps the operator review which calls receive the experiment and where those calls go.

### Delay, abort, and percentage

A delay adds a configured wait to matching requests. An abort returns a configured HTTP status instead of forwarding the request normally. Both forms can have a percentage, which controls how often the configured fault applies among requests that match the route. Without careful scoping, a percentage does not create a safe test cohort by itself. It is a proportion of matched traffic, so match criteria determine the population first.

The percentage is a probability expressed as a value from zero through one hundred. A small sample may not produce exactly that proportion. For example, ten percent across ten matching requests is an expectation, not a guarantee that exactly one request will be faulted. Use enough requests to interpret a percentage sensibly, and inspect results over the same period as the injected rule.

A delay and abort can be combined to test separate behaviors, but a request that receives an abort cannot also complete the delayed upstream call. Design the exercise around a clear question: does a caller respect a latency budget, does it retry an error, or does it present a useful response? Combining faults without defining what each observation means makes results hard to interpret.

### Interaction with application timeouts

A delay can exceed a client or route timeout. In that case the caller may stop waiting before the injected delay ends. A retry policy can create additional attempts, multiplying load during a test. Review route timeout and retry behavior before introducing faults. Keep the experiment's duration and request volume bounded, and ensure the service has capacity to absorb retry traffic.

Fault injection should validate resilience controls, not replace load testing or availability monitoring. It does not reproduce every failure mode: a delayed HTTP response differs from a TCP reset, DNS failure, CPU starvation, or a crashed node. Select the fault that matches the design question and state the limits of the result.

| Mechanism | Request effect | Useful question |
|---|---|---|
| Delay | Waits before completing the matched request path | Does the caller enforce a deadline or degrade gracefully? |
| Abort | Returns a configured HTTP status | Does the caller handle an upstream error without exposing internals? |
| Retry policy | Attempts another request after a qualifying failure | Can retries worsen load or duplicate a non-idempotent operation? |

## How it works in practice

The checkout team labels only synthetic test calls with a header. It first confirms the service host and port, then applies a narrow rule in a non-customer environment. The fault rule below delays a fraction of matching inventory requests and aborts a different fraction. The percentages are illustrative test values, not a recommendation for production traffic.

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: inventory-fault-test
  namespace: retail
spec:
  hosts:
  - inventory.retail.svc.cluster.local
  http:
  - match:
    - headers:
        x-chaos-test:
          exact: enabled
    fault:
      delay:
        percentage:
          value: 10
        fixedDelay: 2s
    route:
    - destination:
        host: inventory.retail.svc.cluster.local
        port:
          number: 8080
```

This first version tests delay only. The team applies it in a test namespace, confirms the route is selected, then sends synthetic requests with the header. It compares end-to-end latency and checkout behavior with the baseline. A request without the header should follow the ordinary route. If that is not true, stop and inspect the match and any other `VirtualService` rules before continuing.

For an error exercise, replace the `fault` block with an abort. Do not retain both examples as separate overlapping rules unless their ordering and matching are intentional.

```yaml
    fault:
      abort:
        percentage:
          value: 5
        httpStatus: 503
```

The team captures the deployed object and test timestamps. It verifies the client-side status and proxy telemetry, and checks whether retries occurred. Next it removes the fault block or deletes the test resource, then repeats the baseline request. Finally, it verifies that the test header does not enter ordinary application traffic through a public gateway or shared client path.

:::warning Common pitfalls
- **Matching every request.** Add a distinctive test header or other narrow criterion and verify an unmatched request.
- **Treating a percentage as an exact count.** Use an adequate sample and interpret it statistically.
- **Blaming the upstream for an injected abort.** Inspect the active route configuration and proxy observations first.
- **Ignoring retries.** A retry policy can multiply requests during a failure experiment. Bound rate and duration.
- **Leaving the rule deployed.** Give the test an owner and remove or disable the fault after collecting evidence.
- **Claiming broad resilience from one fault.** A delay or HTTP abort does not model every network or process failure.
:::

:::predict A test header matches the fault route, and sampled requests receive injected 503 responses while header-free requests remain normal. Checkout logs show retries doubled inventory calls. What should the test owner change before extending the window?
Keep the cohort narrow and shorten or stop the experiment while setting a bounded retry and request budget for the test. The contrasting matched and unmatched results support that the fault scope is working, and the doubled calls show retries amplify load. Do not interpret injected 503s as inventory-originated failures. Record the proxy evidence and remove the fault after the planned observation.
:::

:::exam-lens Exam focus
- Identify the `VirtualService` HTTP route as the place to configure HTTP fault injection.
- Distinguish delayed responses from configured abort responses.
- Explain why match scope is more important than a low percentage alone.
- Recognize that timeout and retry behavior affect the observed result.
:::

## Summary

- Fault injection changes behavior for matched traffic to test caller resilience.
- HTTP delay and abort faults model different failure conditions.
- Match criteria define the cohort; percentage controls the fraction within that cohort.
- Retries and timeouts influence the outcome and may increase load.
- Remove test faults and verify normal traffic after the exercise.
