---
id: lpidev-l-040
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.4
lang: en
title: Instrument, collect, and sample OpenTelemetry traces
summary: Choose instrumentation and Collector pipeline components, then reason about sampling and trace delivery
  during a rollout.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/architecture/
  title: Collector architecture (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - A pipeline defines a path that data follows in the Collector
  - A set of receivers that collect the data.
- url: https://opentelemetry.io/docs/concepts/sampling/
  title: Sampling (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Terminology
  - Head sampling is a sampling technique used to make a sampling decision as early as possible.
- url: https://opentelemetry.io/docs/collector/configuration/
  title: Collector configuration (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - After each pipeline component is configured you must enable it using the pipelines within the service section
    of the configuration file.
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
A delivery platform has added OpenTelemetry SDKs to its API and worker, but the trace backend shows only a few API spans. The platform team needs to determine whether instrumentation, context propagation, Collector routing, or sampling explains the missing worker spans. At the same time, a sudden increase in telemetry volume is filling the team's storage quota.
:::

## What you need to know

### Instrumentation creates useful spans

Instrumentation is the mechanism that produces telemetry around application operations. An application can use automatic instrumentation, manual API calls, or both. Automatic instrumentation can cover supported frameworks and libraries with little application code. Manual instrumentation is appropriate for business operations or libraries that automatic instrumentation does not understand. A library generally uses the API so that the host application can control the SDK and export lifecycle.

OpenTelemetry separates API concepts from SDK behavior. Application code uses the tracing API to create spans and obtain tracers. The SDK supplies runtime behavior such as processors, samplers, and exporters. A TracerProvider is commonly initialized once for the application lifecycle. Initialization needs a Resource that describes the entity producing telemetry, such as service identity and deployment attributes. Do not confuse Resource attributes with attributes that describe one particular span.

Instrumentation should answer an operational question. A server span can describe a request. A client span can describe an outbound call. A manual span may surround a meaningful domain operation such as calculating a shipment quote. Consistent names and semantic conventions make traces easier to query. Avoid recording secrets or unrestricted input. A span is not a secure data vault, and downstream systems may retain or expose its attributes.

An exporter hands spans to a consumer. The consumer may be a development console, an OpenTelemetry Collector, or an observability backend. Sending directly from each application to a backend couples each service to backend configuration. A Collector can centralize receiving, processing, and exporting, while applications emit a standard telemetry protocol to a controlled endpoint.

### The Collector is a typed pipeline

A Collector pipeline follows a receive, process, and export path. Receivers accept or obtain data. Processors can enrich, transform, filter, sample, or drop it. Exporters send data to destinations. The pipeline is typed as traces, metrics, or logs, and each component must support the pipeline's signal. Defining a component in configuration does not necessarily enable it. Components must also be referenced by a pipeline in the `service` section.

The order of processors matters because each processor passes its output to the next. Place policy and transformation steps where they can act on the desired fields. A filter that drops a span before a later enrichment stage prevents that stage from seeing it. Multiple exporters can receive copies at the end of a pipeline, which is useful for controlled dual delivery during a migration. Check the security, retention, and access policy of every destination before duplicating telemetry.

The Collector can receive telemetry from multiple receivers and send it to more than one exporter. An OTLP receiver is commonly used for OpenTelemetry protocol data. A traces pipeline might receive OTLP data, apply a memory limiter and attribute policy, then export to a backend. The exact components depend on the Collector distribution and build. Validate that the selected distribution includes each configured component instead of assuming every optional component is bundled.

| Component | Role in a traces pipeline | Operational check |
|---|---|---|
| Receiver | Accepts incoming trace data | Is the endpoint reachable only by intended clients? |
| Processor | Modifies, filters, or samples data | Is it enabled, ordered correctly, and safe for memory use? |
| Exporter | Sends traces to a destination | Are credentials, destination, and delivery health correct? |
| Extension | Adds Collector capabilities such as diagnostics | Is it enabled in `service.extensions` when required? |

### Sampling changes what is retained

Sampling decides which trace data is processed and exported. It can reduce storage and network costs when traffic volume is high and normal requests are repetitive. Sampling policy has a tradeoff: a trace that is not retained cannot later provide detailed evidence. Measure traffic and define which failure signals must remain visible before lowering coverage.

Head sampling makes an early decision without inspecting the complete trace. A consistent probability decision can use the trace ID so that services agree about whether to record the trace. Its advantage is low overhead and predictable selection. Its limitation is that a decision made at the start cannot know whether the request will later fail or become slow.

Tail sampling waits until more of the trace is available and can consider outcome or latency. This can preserve errors or slow traces while discarding more healthy traffic. It requires buffering and coordination so spans for one trace reach the same decision point. It also adds operational cost and can miss data if spans arrive late or the sampling system is overloaded. Choose a method that matches the actual diagnostic goal and deployment capacity.

Sampling is distinct from filtering and aggregation. Filtering removes data according to a rule. Aggregation summarizes data, often for metrics. Sampling aims to retain a representative subset. For a low-volume regulated service, dropping traces may be inappropriate. For high-volume stable traffic, a measured sample may be adequate, while errors or specific business operations can use a separate retention policy.

### Diagnose missing traces by layer

An empty backend view does not identify which layer failed. Confirm the application created spans, the SDK selected them for recording, the exporter sent them, the Collector received them, the pipeline included the required components, and the final exporter reached the backend. Then inspect propagation across the API-to-worker boundary. A broken context header can create separate traces even when both services export valid spans.

Check Collector self-telemetry and logs as well as application spans. Configuration errors may stop pipeline construction, while network, authentication, or backend errors can prevent export. Run a small controlled request with a known trace identifier and follow it at each hop. Avoid disabling security controls or opening Collector listeners to the public internet as a debugging shortcut.

## How it works in practice

The platform team starts with a local, restricted rollout. The application SDK exports traces using OTLP to a Collector service on the private application network. The Collector configuration below is a structural example; the `otlp` exporter endpoint and transport security settings must match the installed Collector distribution and environment.

```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 127.0.0.1:4317

processors:
  memory_limiter:
    check_interval: 5s
    limit_mib: 512

exporters:
  otlp:
    endpoint: tracing-backend.internal:4317

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [memory_limiter]
      exporters: [otlp]
```

Binding to loopback is suitable only when the sending applications share the host or network namespace. A remote workload needs a reachable private endpoint and appropriate transport security, authentication, and network policy. The team does not copy an example's broad listener address without checking exposure. It also verifies that the Collector build contains the configured OTLP components and that pipeline components appear in the `service.pipelines.traces` list.

The first request is deliberately easy to identify. The operator checks that the API creates a server span and exports it. Next, the worker receives the message and checks whether the propagated context creates the worker span under the expected trace. Then the operator checks Collector receive and export health. This order distinguishes a missing span from an exported span that is disconnected from its parent.

After the end-to-end path works, the team measures span volume and backend retention. If volume is high, it defines a sampling policy in a test environment and compares retained error traces, latency outliers, and normal traffic. A head sampler can make a consistent early choice, but it cannot select a trace based on a later payment failure. A tail policy may preserve failures if spans are routed and buffered so the complete trace can be evaluated. The team records the operational cost and tests late-arriving spans before expanding the policy.

For rollout control, the team sends a limited workload to the new pipeline and compares application request counts with exported traces. It uses a canary route and checks exporter errors, Collector memory, and backend ingestion. It does not infer a 100 percent capture rate from a few successful examples. It documents the expected sampling fraction, exclusions, and retention behavior so incident responders know what an absent trace means.

### Worked diagnostic: locate the break in the trace pipeline

The application confirms that it created a server span, but the Collector's exporter shows no successful trace exports. The configuration defines an OTLP receiver and exporter, yet the `service.pipelines.traces` entry does not reference the receiver. A component definition alone does not make it part of an active pipeline. Verify that the installed Collector distribution supports the components and that the pipeline references the intended receiver, processors, and exporter. After correcting the reviewed configuration, send one identifiable request and check receive and export health. If the server span reaches the backend but the worker span is absent or unparented, investigate context injection and extraction at the queue boundary. Keep sampling as a separate question: head sampling cannot retain a trace based on an error that occurs later.

```oca-lab
{
  "id": "lpidev-l-040-otel-pipeline-triage",
  "type": "branch",
  "title": "Trace spans through an OpenTelemetry pipeline",
  "prompt": "Check component wiring before sampling and propagation.",
  "start": "pipeline",
  "nodes": {
    "pipeline": {
      "prompt": "The SDK creates a server span, but the Collector exports none. The OTLP receiver is defined but omitted from `service.pipelines.traces`. What is the next step?",
      "choices": [
        {"label": "Change the sampling ratio first so more spans are retained by a pipeline that is not receiving them.", "verdict": "avoid", "outcome": "Tune sampling before enabling the route", "explain": "The receiver is not referenced by the active traces pipeline. Sampling cannot preserve spans that never enter that pipeline."},
        {"label": "Wire the supported receiver, processors, and exporter into the typed traces pipeline, then test receive and export health.", "next": "sampling", "verdict": "best", "outcome": "Enable and verify the configured pipeline", "explain": "Collector components must be referenced under `service.pipelines.traces` before they process trace data."}
      ]
    },
    "sampling": {
      "prompt": "The server span now exports, but payment failures are missing selectively. The service uses head sampling at request start. What should the team evaluate?",
      "choices": [
        {"label": "Check the sampling policy and whether complete spans reach a supported tail-sampling path; head sampling cannot choose based on a later payment error.", "verdict": "best", "outcome": "Match the sampling method to the retention requirement", "explain": "A head decision occurs before the later failure is known. Tail sampling can preserve selected outcomes only when the complete trace is routed and buffered for evaluation."},
        {"label": "Increase the Collector receiver count and assume the missing error spans will appear without changing the sampling design.", "verdict": "avoid", "outcome": "Confuse ingestion capacity with selection policy", "explain": "A larger receiver does not change an early head-sampling decision. Verify the sampling stage and complete-trace handling separately."}
      ]
    }
  },
  "trademark": "Illustrative, simulated OpenTelemetry Collector operations exercise."
}
```

:::predict The SDK creates a server span, but the Collector exports none. Its OTLP receiver is defined, while `service.pipelines.traces` does not reference it. What should be corrected first?
Add the supported receiver to the intended typed traces pipeline, verify processors and exporter references, then test an identifiable request and inspect receive and export health. A defined component is not active until the service pipeline uses it.
:::

:::warning Common pitfalls
- **Configuring a component but not enabling it.** Reference it in the correct typed pipeline under `service`.
- **Assuming the Collector has every component.** Verify the distribution and supported component set.
- **Using head sampling to retain future errors selectively.** Choose a decision point that can observe the needed outcome.
- **Treating missing backend data as an instrumentation defect.** Trace the whole route from SDK through Collector to exporter.
- **Opening a listener broadly during troubleshooting.** Restrict network reachability and use a controlled test client.
- **Sampling without documenting gaps.** State what proportion and which classes of traces may be absent.
:::

:::exam-lens Exam focus
- Distinguish application instrumentation, SDK, exporter, and Collector responsibilities.
- Order receiver, processor, and exporter roles in a pipeline.
- Recognize that configured Collector components must be enabled in `service.pipelines`.
- Compare early head decisions with policies that inspect completed traces.
- Troubleshoot span creation, propagation, reception, and export as separate stages.
:::

## Summary

- Instrumentation creates spans around operations that matter to diagnosis.
- Resources describe the emitting entity; span attributes describe an operation.
- Collector pipelines receive, optionally process, and export one signal type.
- Component configuration alone does not activate a Collector component.
- Sampling reduces retained volume but can remove evidence needed later.
- Validate trace flow layer by layer and secure each telemetry endpoint.
