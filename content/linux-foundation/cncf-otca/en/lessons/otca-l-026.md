---
id: otca-l-026
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-4.2
lang: en
title: Debug a telemetry pipeline one hop at a time
summary: Isolate missing or delayed telemetry by checking each Collector pipeline stage and boundary.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/troubleshooting/
  title: OpenTelemetry Collector troubleshooting
  checked: '2026-12-13'
  expect:
  - The Collector provides a variety of metrics, logs, and extensions for debugging issues
  - How is the telemetry being ingested into this component?
- url: https://opentelemetry.io/docs/collector/
  title: OpenTelemetry Collector documentation
  checked: '2026-12-13'
  expect:
  - receivers
  - processors
  - exporters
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
A hospital scheduling platform reports that traces from two application clusters stopped appearing in the central observability backend after a Collector configuration rollout. Application logs still show requests completing, and the central dashboard has partial data from another region. The on-call engineer needs to locate the first failing hop without changing production routing blindly.
:::

## What you need to know

### A pipeline has observable stages

An OpenTelemetry Collector pipeline connects receivers, processors, and exporters for a signal such as traces, metrics, or logs. A component can be declared in configuration without being enabled in a service pipeline. A receiver must be connected to the appropriate pipeline to accept data. Processors run in the configured sequence, so filtering, transformation, batching, and memory controls can affect what reaches an exporter. An exporter then sends data to its destination.

“The dashboard is empty” does not identify which stage failed. The application may not be sending data, the receiver may not listen on the expected endpoint, a processor may discard or transform it, or the exporter may fail to deliver it. The backend may also reject data or display it under a different service identity. Establish evidence at each boundary before changing configuration.

### Follow the signal across every hop

For a multi-Collector route, make a hop table. At each component, verify log errors, ingestion, modifications, export, payload format, next-hop settings, and network policy. This sequence narrows the search. If the first Collector receives spans and its local debug exporter shows them, the application and receiver path are likely working. If the next Collector has no receive evidence, investigate the connection between those components and the next receiver configuration.

Collector internal telemetry helps identify load and exporter trouble. Examine receive, processor, and export behavior using the metrics available for the deployed distribution and version. Collector logs provide component errors and connection failures. zPages and other extensions can expose live receiver and exporter activity. Enable diagnostic endpoints only on an appropriate restricted interface and remove or disable temporary troubleshooting exposure when the investigation ends.

### Interpret missing data carefully

Data can disappear before export if a receiver is not enabled in a pipeline, a processor filters it, or the Collector cannot keep up. Drops can occur when the Collector is undersized or an exporter destination is unavailable or slow. Queue and retry behavior can help with transient destination problems, but it does not repair a wrong endpoint, invalid credentials, incompatible signal, or permanent rejection. A queue can also consume memory or disk, so configure it according to the deployment’s resource and durability needs.

An exporter failure commonly points to network configuration, exporter settings, or an unavailable destination. DNS, firewall, proxy, TLS, and authentication should be checked as distinct possibilities. A successful TCP connection alone does not prove that the destination accepts the telemetry protocol or schema. Similarly, a healthy Collector process does not prove that every signal pipeline is functioning.

| Observation | Likely area to inspect next | Evidence to collect |
|---|---|---|
| No receiver activity | Client, endpoint, receiver, or pipeline wiring | Client config, receiver logs, listener reachability |
| Receiver sees data, processor output differs | Processor order or conditions | Sanitized before and after samples |
| Export attempts fail | Exporter, destination, credentials, or network | Exporter logs, DNS and policy checks |
| Export succeeds but backend view is empty | Backend ingestion, query, or resource identity | Backend acceptance and service attributes |

### Use a controlled test signal

When production evidence is ambiguous, send a small synthetic payload through a restricted test path. A debug exporter can confirm whether a Collector receives, processes, and exports data. Local output is useful for configuration verification and network debugging because it shows what the Collector processed without depending on the production backend. Keep the payload free of real personal or clinical data.

Do not install a second Collector or redirect all production traffic as the first diagnostic step. A focused test isolates one boundary and limits operational impact. If a change is required, define a rollback condition, apply it to a controlled instance or small subset where possible, and compare the same synthetic signal before and after.

## How it works in practice

The hospital rollout changed the central exporter endpoint. First check Collector logs and internal telemetry for the affected instances. Confirm that the traces pipeline names the expected receiver and exporter. If receiver activity is absent, verify that the application endpoint, protocol, and receiver pipeline match. Do not start by editing the backend query because the failure began immediately after a Collector configuration change.

Next, direct one synthetic trace to a restricted Collector instance with a debug exporter. Check that the exporter output contains a resource and spans. If it does, repeat at the next hop or temporarily use a local endpoint on that hop. Compare the output before and after processors. A missing span after a filter points toward processing configuration. A complete sample at the first Collector but none at the second points toward export, network, or receiving configuration.

Record each observation with timestamp, instance, signal, and sanitized identifiers. Avoid including patient names, tokens, or production trace identifiers in broad incident channels. Validate DNS resolution and network policy from the Collector’s runtime environment, not from an engineer laptop. Check TLS and authentication using the approved secret mechanism; never paste credentials into a diagnostic configuration or ticket.

After correcting the endpoint, verify that the Collector reports successful export and that the backend accepts the synthetic trace. Then confirm a real service trace using an approved restricted dashboard. Watch internal telemetry for drops or queue growth during the rollout. Remove the temporary debug route and diagnostic exposure, preserve the change record, and document the failing hop and the evidence that ruled out the others.

### Pipeline investigation: locate where the canary disappears

A canary deployment sends one synthetic trace every minute. The application reports successful export, yet the trace is absent from search. The on-call engineer has three hypotheses: the client targets the wrong receiver, a Collector processor drops the canary, or the backend accepts the export but indexes it under an unexpected service name. A healthy pod status alone cannot distinguish them.

The engineer uses one unique synthetic trace identifier and checks evidence in order. Client diagnostics show the configured Collector endpoint and a successful export response. Receiver accepted-span counts increment at the matching time. A sanitized local debug output from a restricted staging copy contains the identifier after the processor chain, so a filter drop is unlikely there. In production, exporter success counters increase, but the backend query used the canary's old service name. Resource attributes in the processed sample show the new service name introduced by the deployment. Thus the trace reached export, and the apparent absence comes from the search predicate rather than transport failure.

The operator updates the canary query to search by the stable synthetic identifier and verifies the record in the expected time range. They separately confirm the intended service-name change with the application owner, then update the dashboard selector in a reviewed change. The team does not restart Collectors or alter the exporter endpoint because the evidence already crosses those boundaries. A final run confirms the identifier appears in the backend and that the dashboard includes the new service name. The case records which evidence came from client, receiver, processed output, exporter, and backend so future responders can repeat the path without turning on broad debug logging.

```oca-lab
{
  "id": "otca-l-026-hop-diagnostic-branch",
  "type": "branch",
  "start": "first-boundary",
  "nodes": {
    "first-boundary": {
      "prompt": "The application reports successful export, but the trace is not searchable. What evidence should you collect first?",
      "choices": [
        {
          "label": "Use one synthetic trace ID and compare client, receiver, and pipeline evidence",
          "next": "search-boundary",
          "outcome": "Correct. A stable identifier lets you follow the same signal across hops.",
          "verdict": "best",
          "explain": "Boundary-specific evidence narrows the first point where the signal disappears."
        },
        {
          "label": "Restart every Collector instance",
          "outcome": "A restart can erase useful evidence and does not isolate a hop.",
          "verdict": "avoid",
          "explain": "First locate whether ingress, processing, export, or search is failing."
        }
      ]
    },
    "search-boundary": {
      "prompt": "Receiver and exporter counters advance, and processed output has the ID. What check best distinguishes delivery from a query mismatch?",
      "choices": [
        {
          "label": "Add a filter exception for the service immediately",
          "outcome": "This changes processing without evidence that processing removed the trace.",
          "verdict": "avoid",
          "explain": "The signal is present after processing, so inspect backend search and resource labels first."
        },
        {
          "label": "Search the backend by the exact ID and inspect its stored resource attributes",
          "outcome": "Correct. This tests final presence independently of the dashboard predicate.",
          "verdict": "best",
          "explain": "A changed service attribute can hide a stored record from an old query."
        }
      ]
    }
  },
  "title": "Locate the missing canary span"
}
```

:::predict A controlled span increments receiver and exporter success counters, but a dashboard lookup returns nothing. Which evidence should you inspect before changing the pipeline?
Check the exact identifier, time range, and resource attributes in backend search. A changed service name can invalidate a query even when the signal was delivered.
:::

:::warning Common pitfalls
- **Restarting every Collector at once.** Identify the failing hop first and limit the change scope.
- **Checking only process health.** A running Collector can have an inactive or failing signal pipeline.
- **Assuming a declared receiver is active.** Confirm it is referenced by the service pipeline.
- **Treating a debug export as proof of backend ingestion.** Validate the final destination and backend acceptance separately.
- **Changing processors before capturing input and output.** Compare sanitized samples to locate where content changes.
- **Using a laptop network test as deployment evidence.** Test DNS, proxy, firewall, and routing from the Collector environment.
:::

:::exam-lens Exam focus
- Trace a telemetry failure through receiver, processor, exporter, and destination stages.
- Distinguish no ingestion from processing loss and export failure.
- Select logs, internal telemetry, local exporters, or extensions for a specific diagnostic question.
- Recognize configuration wiring and network policy as separate failure areas.
- Use a controlled synthetic signal to test a suspected hop.
:::

## Summary

- Diagnose from the source toward the destination, one pipeline hop at a time.
- Confirm pipeline wiring as well as component declarations.
- Compare evidence before and after processors to detect filtering or transformation.
- Collector logs, internal telemetry, zPages, and debug exporters answer different questions.
- Verify backend acceptance and remove temporary diagnostics after the incident.
