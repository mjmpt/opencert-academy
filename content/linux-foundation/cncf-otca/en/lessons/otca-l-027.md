---
id: otca-l-027
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-4.3
lang: en
title: Protect application behavior when telemetry export fails
summary: Handle instrumentation and Collector failures without turning an observability outage into an application
  outage.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/error-handling/
  title: Error handling in OpenTelemetry
  checked: '2026-12-13'
  expect:
  - MUST NOT throw unhandled exceptions at runtime
  - prefer to lose telemetry data rather than have the library significantly change the behavior
- url: https://opentelemetry.io/docs/collector/resiliency/
  title: Collector resiliency
  checked: '2026-12-13'
  expect:
  - retry mechanism with exponential backoff and jitter
  - queue is full
- url: https://opentelemetry.io/docs/collector/troubleshooting/
  title: Collector troubleshooting
  checked: '2026-12-13'
  expect:
  - configure the queued retry options
  - destination is unavailable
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
A regional online retailer sees its trace backend reject traffic during a maintenance window. Checkout requests still complete, but application logs show repeated exporter errors and the Collector queue grows. The operations lead needs a response that protects customer transactions, limits telemetry loss, and gives responders evidence about which stage is failing.
:::

## What you need to know

### Application behavior has priority

Telemetry supports diagnosis, but most instrumentation work is not part of the application’s business transaction. OpenTelemetry’s error handling specification reflects this boundary. Implementations must not throw unhandled runtime exceptions because an exporter cannot reach its endpoint. A tracing backend outage should not cause a payment request to fail when the payment service itself is healthy. This is a design constraint for SDKs, exporters, and instrumentation integrations, and an operational principle for administrators configuring them.

That principle does not mean errors should disappear without evidence. A failed export can indicate bad credentials, a DNS failure, an invalid endpoint, incompatible protocol settings, rate limiting, or a destination outage. The SDK or Collector should report diagnostic information through its own logs or self-observability. Administrators must monitor those signals separately from application health. Otherwise, a system can remain available while silently losing the telemetry needed for incident analysis.

### Find the failure boundary

Telemetry moves through several independent stages. An application creates spans, metrics, or logs. An SDK processor may batch or filter them. An exporter sends them to a Collector or backend. A Collector receiver accepts data, processors transform it, and an exporter forwards it. A failure at one stage looks different from a failure at another. If no data reaches the Collector, inspect client endpoint settings, network path, and receiver configuration. If data reaches the Collector but not the backend, inspect exporter configuration, credentials, DNS, firewall, proxy, and backend health.

The OpenTelemetry Collector troubleshooting guide recommends checking Collector logs and using a local debug exporter to determine whether data is received, processed, and exported. A local debug exporter can confirm that a test signal crossed the pipeline without involving the production destination. Use a small, controlled sample because diagnostic output may expose attributes that should not be broadly retained. Do not treat the debug exporter as a durable backend or leave verbose output enabled without an operational reason.

### Retries and queues reduce transient loss

Collector exporter sending queues can absorb a short interruption. Retry behavior can wait and try again after a temporary error. The resiliency documentation describes exponential backoff with jitter and configurable queue and retry settings. Backoff prevents a fleet of Collector instances from immediately hammering a recovering endpoint at the same instant. A queue buys time, but it does not create unlimited storage or guarantee delivery.

When input arrives faster than successful output, the queue grows. A full queue forces a tradeoff: incoming telemetry can be dropped, or upstream pressure can be applied where the architecture supports it. Persistent queues can preserve queued data across some Collector restarts when configured, but they consume disk, depend on storage health, and still have finite capacity. Retries also have a bound. Administrators should alert on queue occupancy, send failures, retry activity, and dropped data, then set capacity based on the expected outage and ingestion rate.

The application SDK and the Collector solve related but distinct problems. SDK batch processors reduce per-span export overhead and may queue a bounded amount in process memory. Collector exporter queues buffer after data reaches that Collector. A healthy Collector queue cannot recover telemetry that the application never sent. Likewise, an SDK buffer cannot repair a Collector exporter that has permanently invalid credentials. Identify which component owns each retry, queue, and error metric before changing settings.

### Classify errors before changing policy

Transient failures include a short network interruption, a temporarily unavailable backend, or a service response that explicitly asks the client to retry. Permanent failures include malformed configuration, an unsupported endpoint, expired credentials, or data the destination will always reject. Retrying a permanent error adds load and delays useful diagnosis. Failing immediately on a brief outage can discard data that a bounded queue could deliver later. A response policy should reflect the error class and the operational tolerance for delay and loss.

Telemetry is usually best effort relative to application behavior, but the phrase does not excuse weak operations. If a regulated service depends on traces for a control, the organization may need redundant collection paths, local persistence, or a separate audit record. It should not make a business request synchronously depend on an external telemetry backend unless that dependency is an explicit application requirement. Telemetry and application availability should have separate health checks and incident criteria.

## How it works in practice

During the retailer’s incident, the on-call engineer first checks whether the application’s request error rate changed. It did not. Next, the engineer checks Collector logs, exporter failure metrics, queue occupancy, and dropped data. The queue is rising and the backend reports temporary unavailability. The receiver continues to accept telemetry, so the failure is at the Collector exporter boundary rather than at SDK instrumentation or network ingress.

The team confirms the exporter endpoint and credentials against the approved deployment configuration. It then estimates how long the queue can absorb incoming traffic using measured batch size and the configured capacity. The operator checks whether persistent queue storage is enabled and whether its volume has free space. If the estimated outage exceeds available capacity, the team raises an incident and communicates that some observability data may be lost. It does not restart healthy application services or disable error handling in the SDK.

For a staging reproduction, the team temporarily configures a local debug exporter and sends one representative test request. The test verifies receipt and processing, then the production exporter is tested separately. The team removes sensitive payload fields from diagnostic output and restores the normal pipeline after the check. It uses Collector self-telemetry and logs to verify recovery, rather than assuming that a green application health check means telemetry is flowing.

An operational sequence is:

1. Compare application errors and latency with Collector and backend health.
2. Locate the first stage that stops making progress: SDK, receiver, processor, exporter, or destination.
3. Check endpoint, DNS, firewall, proxy, authentication, and backend response details.
4. Confirm queue growth, retry behavior, storage headroom, and dropped-data indicators.
5. Apply a bounded retry or queue change only when it addresses the observed failure.
6. Verify that backlog drains and that fresh telemetry arrives after recovery.
7. Record the incident, including any known gap, and remove temporary diagnostics.

| Failure response | Appropriate use | Main limitation |
|---|---|---|
| Bounded retry with backoff | Temporary destination or network interruption | Cannot correct invalid configuration or credentials |
| In-memory sending queue | Short outage when Collector remains running | Queue is lost on process or host failure |
| Persistent sending queue | Restart resilience where disk-backed storage is configured | Finite disk, storage failure, and replay delay remain possible |
| Debug exporter | Controlled test to inspect received or processed telemetry | Diagnostic output is not a production delivery guarantee |
| Drop telemetry under pressure | Protect application and Collector when capacity is exhausted | Creates an observability gap that must be visible to operators |

### Export outage: protect requests while measuring loss risk

An online retailer sees a temporary rise in telemetry export failures during a backend maintenance window. Customer request latency and application error rate remain within their usual range. The Collector exporter reports retryable failures, the sending queue grows from 22 to 68 percent, and the configured persistent queue volume has ample free space. Operators consider whether to increase retries, restart the service, or block application traffic until telemetry returns.

The team compares request health with telemetry health and confirms that the application SDK exports asynchronously. Receiver counts remain stable, and failures begin only at the Collector exporter. Backend responses identify temporary unavailability rather than rejected credentials. A deployment review shows no change to endpoint or authentication. Those observations support a transient destination outage and weaken both the invalid-credentials and source-instrumentation explanations. Queue growth is measured over successive intervals, allowing the on-call engineer to estimate whether existing capacity can cover the maintenance window without assuming that a queue is unlimited.

The operator keeps customer traffic flowing, retains bounded retry and queue behavior, and alerts the backend owner with the observed response and queue slope. They do not restart healthy application services or make a synchronous telemetry dependency. When the destination recovers, the exporter begins draining backlog; queue occupancy falls, and newly generated telemetry is also accepted. The team checks for dropped-data indicators and documents any gap if present. This resolution treats observability delivery as a separately monitored service and bases the decision on error classification, queue headroom, and recovery evidence rather than the presence of an exporter error alone.

```oca-lab
{
  "id": "otca-l-027-export-resilience-branch",
  "type": "branch",
  "start": "error-class",
  "nodes": {
    "error-class": {
      "prompt": "Requests are healthy, the exporter reports temporary destination unavailability, and its queue is growing. What is the best next action?",
      "choices": [
        {
          "label": "Make customer requests wait until telemetry export succeeds",
          "outcome": "This couples application availability to a telemetry backend outage.",
          "verdict": "avoid",
          "explain": "The evidence shows a downstream telemetry failure while application health remains normal."
        },
        {
          "label": "Measure queue slope, configured capacity, storage health, and dropped-data indicators",
          "next": "recovery-check",
          "outcome": "Correct. This determines the real time and loss budget.",
          "verdict": "best",
          "explain": "A bounded queue can bridge some outages, but its usable capacity must be measured."
        }
      ]
    },
    "recovery-check": {
      "prompt": "The destination recovers and queue occupancy begins falling. Which check confirms safe recovery?",
      "choices": [
        {
          "label": "Confirm backlog drains, fresh telemetry arrives, and dropped-data indicators are reviewed",
          "outcome": "Correct. Recovery includes both backlog progress and current delivery.",
          "verdict": "best",
          "explain": "A falling queue alone does not confirm fresh data or reveal earlier loss."
        },
        {
          "label": "Disable retries because the backend is responding now",
          "outcome": "This removes resilience without proving the path is stable.",
          "verdict": "avoid",
          "explain": "Keep the bounded policy and verify sustained delivery before closing the incident."
        }
      ]
    }
  },
  "title": "Assess an exporter interruption"
}
```

:::predict Application health is normal, exporter retries rise, and the destination reports temporary unavailability. Which evidence determines whether the bounded queue can bridge the interruption?
Measure queue growth and available configured capacity, including persistent storage health, while tracking dropped data. Do not infer unlimited buffering from a retry policy.
:::

:::warning Common pitfalls
- **Making application requests wait for a remote telemetry backend.** Keep exporter work asynchronous and bounded so backend latency does not become customer latency.
- **Treating a queue as infinite storage.** Calculate how long it can absorb the measured input rate, and alert before it fills.
- **Retrying every failure indefinitely.** Correct endpoint and authentication defects directly, and keep transient retries bounded.
- **Restarting the whole service before locating the failing stage.** Inspect receiver, processor, exporter, and destination evidence first.
- **Equating an application health check with telemetry health.** Track delivery and dropped-data indicators independently.
- **Leaving verbose debug output on.** Limit its scope and duration, and account for sensitive attributes in the output.
:::

:::exam-lens Exam focus
- Explain why telemetry exporter errors should not cause unhandled application runtime failures.
- Distinguish application availability from successful telemetry delivery.
- Choose retries and queues for temporary failures while recognizing their finite capacity.
- Trace a missing-data symptom to SDK, receiver, processor, exporter, network, or backend.
- Use logs, self-observability, and a controlled local exporter to isolate a pipeline stage.
:::

## Summary

- OpenTelemetry error handling protects application behavior while still encouraging useful diagnostics.
- A pipeline failure must be localized before an operator changes retry or queue settings.
- Retries and queues can bridge temporary outages, but capacity and duration are finite.
- Application health and telemetry delivery need separate monitoring.
- Debug exporters help isolate a stage when used carefully and temporarily.
