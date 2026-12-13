---
exam: cncf-otca
lang: en
level: Associate
summary: Build practical skill across OpenTelemetry fundamentals, API and SDK behavior, Collector pipelines, and pipeline maintenance.
audience: Administrators and developers preparing for the OpenTelemetry Certified Associate exam who need to interpret
  observability data.
goal: Instrument services, configure and operate telemetry pipelines, and diagnose data quality, delivery, context, and schema issues.
topics:
- Observability concepts, telemetry signals, semantic conventions, and instrumentation
- OpenTelemetry data models, APIs, SDK configuration, sampling, and signal pipelines
- Context propagation, resources, instrumentation scope, and agents
- Collector components, deployment patterns, scaling, routing, and transformations
- Pipeline troubleshooting, error handling, resiliency, and schema evolution
origin: ai-draft
status: draft
sources:
- url: https://opentelemetry.io/docs/concepts/signals/
  title: Signals | OpenTelemetry
  checked: '2026-12-13'
  expect:
  - The purpose of OpenTelemetry is to collect, process, and export
  - The path of a request through your application
- url: https://opentelemetry.io/docs/concepts/
  title: OpenTelemetry Concepts
  checked: '2026-12-13'
  expect:
  - This section covers data sources and key components of the OpenTelemetry project
  - This section covers data sources and key components of the OpenTelemetry project
---

A checkout latency alert gives you a symptom, not a cause. This course follows telemetry from application instrumentation through SDK processing and Collector delivery to operational diagnosis.

Across all four OTCA domains, the lessons compare traces, metrics, logs, and profiles; explain semantic conventions, resources, scopes, APIs, SDKs, and context propagation; and work through Collector configuration, deployment, scaling, transformations, and troubleshooting. Scenarios also address sampling, signal loss, error handling, privacy, and schema changes so that operational conclusions match the evidence the pipeline can actually provide.
