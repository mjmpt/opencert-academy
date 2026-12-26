---
id: otca-l-017
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.5
lang: en
title: Follow a span through the SDK pipeline
summary: Trace a span from creation through processing and export, then plan safe shutdown and queue behavior.
scenario: A regional billing service has complete spans in local debug output but gaps in its central trace backend
  during traffic bursts. The platform team needs to distinguish SDK processing and export stages, then choose checks
  that do not hide dropped data.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/trace/sdk/
  title: OpenTelemetry Tracing SDK specification
  checked: '2026-12-13'
  expect:
  - Built-in span processors are responsible for batching
  - The updated configuration MUST also apply to all already returned Tracers
  - ForceFlush MUST invoke ForceFlush on all registered SpanProcessors
  - Shutdown MUST be called only once for each TracerProvider instance
  - ForceFlush SHOULD only be called in cases where it is absolutely necessary
- url: https://opentelemetry.io/docs/concepts/components/
  title: OpenTelemetry components
  checked: '2026-12-13'
  expect:
  - 'SDK: Defines requirements for a language-specific implementation of the API.'
  - The OpenTelemetry Collector is a vendor-agnostic proxy that can receive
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
A regional billing service has complete spans in local debug output but gaps in its central trace backend during traffic bursts. The platform team needs to distinguish SDK processing and export stages, then choose checks that do not hide dropped data. The service runs continuously, so a change that blocks request threads or loses queued spans during shutdown needs a controlled rollout.
:::

## What you need to know

### The SDK owns an in-process pipeline

The OpenTelemetry API lets application code create telemetry without deciding how every span reaches a destination. The SDK supplies the implementation and connects recording spans to processing and export. Think of the trace path as a sequence: application instrumentation starts and ends a span, registered span processors observe lifecycle events, processors prepare exportable data, and an exporter sends it to a destination. The exporter is the transport or destination adapter. It does not decide which application operation should be represented as a span.

A span processor is a lifecycle hook registered on a tracer provider. Processors are invoked in registration order. A configured processor can lead to its own exporter, so a provider can contain more than one pipeline. This matters when teams send production traces to a collector while retaining a separate diagnostic path. Do not assume that adding an exporter by itself registers a complete path. Confirm how the SDK for the language wires the exporter and processor together.

Processors act on spans that are recording. A span that is not recording will not produce the normal recorded span data for export. Sampling decisions, SDK configuration, and instrumentation are therefore upstream of a missing-export symptom. If a trace is absent, investigate whether it was created and recorded before blaming network delivery.

### Simple and batch processing trade different costs

The simple processor forwards each ended span to its exporter promptly. That behavior is useful for a small diagnostic program or a controlled test, but repeated export calls can add latency and overhead to application work. The batch processor collects ended spans and exports groups. Batching can reduce repeated transport work, but queued data introduces delay and a finite capacity.

The specification describes a standard batch processor queue default of 2048 spans and a scheduled delay default of 5000 milliseconds. When the queue is full, spans are dropped. These values describe specification defaults, not a guarantee that every language distribution or vendor package has identical configuration names and behavior. Check the language SDK configuration before changing production values. A larger queue may absorb a short burst, but it does not fix a permanently slow or unavailable backend. It can also retain more data in process memory.

An exporter can fail or time out independently of span creation. The processor and exporter path must be diagnosed as a pipeline. Check the SDK's own diagnostic output, exporter endpoint and protocol configuration, network reachability, and backend ingestion health. Compare attempted and accepted records where those measurements are available. A backend showing fewer traces alone cannot identify which stage lost them.

### Flush and shutdown are lifecycle operations

`ForceFlush` asks processors to complete pending work as soon as possible. It is a hint, not a substitute for normal batching or a promise that a remote backend has indexed every span. The specification says it is intended for cases where it is necessary, such as a function runtime that may suspend a process before export completes. A graceful SDK shutdown includes the effects of flush and gives processors a chance to clean up.

A flush can still fail, time out, or be constrained by the timeout chosen by the implementation. A service should not call flush on every request. That would turn a background export pipeline into synchronous work and could harm request latency. Instead, use lifecycle hooks at process termination or a runtime boundary where execution is about to stop. Leave enough termination time for the configured SDK to flush and close, and record a useful signal if shutdown cannot complete.

### Compare pipeline components

| Component | Responsibility | Useful diagnostic question |
|---|---|---|
| Instrumentation and tracer | Creates spans for operations | Did the expected operation start and end a span? |
| Sampler and recording state | Determines whether span data is recorded | Was the span sampled and recording? |
| Span processor | Receives span lifecycle events and queues or forwards data | Is the processor running, full, or shutting down? |
| Exporter | Converts and sends exportable data | Is the endpoint reachable and accepting the configured protocol? |
| Collector or backend | Receives, processes, stores, and displays telemetry | Did data arrive and pass downstream processing? |

## How it works in practice

A team can narrow the billing-service gap without changing sampling first. First reproduce the burst in a staging environment and confirm the span appears as recording before it ends. Next inspect SDK diagnostics for queue-full drops and export errors. Confirm that the exporter endpoint matches the environment and that a collector receiver is listening. Finally compare exporter success with collector received and exported telemetry. These observations locate the failing boundary instead of treating every absence as a sampling problem.

For a short-lived worker, arrange shutdown using the language SDK's documented lifecycle API. The following is pseudocode, not a language-specific API contract:

```text
on process termination:
    stop accepting new work
    wait for active requests to finish
    result = tracerProvider.shutdown(configured_timeout)
    if result is failure or timeout:
        report shutdown failure through the service's normal health channel
```

For a continuously running service, do not flush after each span. Let the batch processor export according to its schedule and queue threshold. If the team increases queue capacity, first measure memory under the expected span size and burst duration. Then ensure the exporter can drain faster than the long-term arrival rate. A queue is a buffer, not durable storage. A process crash can still discard in-memory spans.

A practical incident record should state the tested SDK version, processor type, effective queue and delay settings, exporter target, observed drop or failure counters, and the time window. Avoid recording credentials or sensitive span attributes in the incident. Change one stage at a time in a controlled rollout, and compare the same traffic pattern before and after.

### Incident review: spans visible locally but absent centrally

A billing service emits complete spans to a local debug exporter, yet the central backend shows gaps during a burst. The first tempting explanation is that instrumentation failed to create spans. The local output argues against that for the inspected process and interval, but it does not prove every request was instrumented. The team writes down the exact time range, SDK version, process instance, and a few trace IDs, then compares local creation with the configured processor and exporter path.

A second explanation is exporter connectivity. The SDK's batch processor can hold spans before export, so a remote endpoint outage may produce exporter errors or a growing queue even while application code creates spans successfully. The operator checks exporter failure counters, queue occupancy and the timestamps of connection errors. In this case, errors begin at the same time as the backend gaps, while the local debug output remains complete. This supports an export-path issue, but the team also checks whether the backend rejected data after accepting the connection.

A third explanation is overload or queue pressure. During the burst, the queue reaches its configured capacity and drop counters increase. The exporter error rate also rises. A short test with lower traffic shows successful exports, but this alone cannot distinguish capacity limits from an intermittent network path. The team compares a stable interval, the burst interval, and a controlled replay with the same service version. It avoids forcing flushes on every request because that would add synchronous work to the request path and could conceal the normal batching behavior being investigated.

The resolution is staged. First the platform owner verifies the endpoint and backend acceptance records for the matching timestamps. Then the application owner checks processor and exporter settings, including the effective queue configuration and shutdown behavior. A canary with a measured traffic profile is observed for queue growth, export failures, and backend arrivals. Only after the evidence points to sustained throughput pressure does the team adjust capacity or queue behavior. If network errors dominate instead, changing queue size would only delay the symptom and could increase memory use.

Shutdown is part of the same operational story. A process restart can end with spans waiting in memory. The service should invoke SDK shutdown as part of orderly termination and respect the environment's termination deadline. A force flush is for cases that require it, not a substitute for a normal lifecycle. The team tests termination under a representative queue load and checks whether the configured shutdown window allows the processor to export pending spans. It does not promise durability when the queue is in memory or when the process is killed before shutdown completes.

The incident record distinguishes three quantities: spans ended by the application, spans accepted by the processor, and spans confirmed by the backend. These are not interchangeable. An increase at the first stage with a decline at the last narrows the fault to processing, export, transport, or backend ingestion. A single successful trace proves only that one item traversed the path. Counters and repeated samples are needed to judge a burst.

:::predict Local debug output contains the expected trace IDs. During the same burst, the batch queue reaches capacity, drop counters increase, and the exporter reports connection failures. What should the operator verify before changing the queue size?
Correlate exporter errors with backend acceptance and network evidence, then confirm the effective queue settings and reproduce the traffic pattern on a canary. Queue pressure is real, but a larger in-memory queue may only postpone loss if the endpoint remains unreachable. Preserve the normal request path and test graceful shutdown separately.
:::

:::warning Common pitfalls
- Blaming the collector before checking whether spans were recorded and passed to a processor. Verify the in-process stages first.
- Treating a batch queue as durable storage. It is a finite in-memory buffer and can drop data when full.
- Increasing queue size without measuring memory or exporter drain rate. This can delay the failure while increasing resource pressure.
- Using a simple processor in a high-volume service without considering synchronous export overhead. Match processor behavior to workload and SDK guidance.
- Calling flush for every request. Reserve it for lifecycle boundaries where pending data might otherwise be lost.
- Assuming a successful flush means the backend query interface already displays every record. Separate export completion from backend processing and indexing.
:::

:::exam-lens Exam focus
- Identify the processor as the bridge between span lifecycle events and exporter work.
- Distinguish immediate simple processing from batch collection and export.
- Recognize that a full batch queue can drop spans and that buffering cannot repair sustained downstream failure.
- Trace missing data through recording, processing, export, and receiving stages.
- Choose flush or shutdown at an appropriate lifecycle boundary rather than on every request.
:::

## Summary

- SDK pipelines connect recording spans to processors and exporters.
- Processors run in registration order and can be associated with individual exporters.
- Simple processing forwards ended spans promptly; batching groups them behind a finite queue.
- Queue size and scheduled delay affect loss, memory use, and export latency.
- Flush and shutdown help complete pending work at process boundaries, subject to timeouts.
- Diagnose the boundary where data disappears before changing sampling or queue settings.
