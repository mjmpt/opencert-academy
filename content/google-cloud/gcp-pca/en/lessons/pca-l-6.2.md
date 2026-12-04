---
id: pca-l-6.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.2]
lang: en
title: "Google Cloud Observability: monitoring, logging, profiling and alerting strategies"
summary: "How to use Google Cloud Observability in production: Cloud Monitoring metrics, dashboards and uptime checks, Cloud Logging with log routing and Log Analytics, Cloud Trace and Cloud Profiler, OpenTelemetry, and alerting strategies."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview"
    checked: 2026-11-24
    expect: ["cloud monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview"
    checked: 2026-11-24
    expect: ["cloud logging"]
  - url: https://cloud.google.com/profiler/docs/about-profiler
    title: "About Cloud Profiler"
    checked: 2026-11-24
    expect: ["profiler"]
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Cloud Monitoring)"
    checked: 2026-11-24
    expect: ["alerting"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview"
    checked: 2026-11-24
    expect: ["trace"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A fintech company runs 40 services on GKE and Cloud Run across two regions. Each team set up its own monitoring: some use only default metrics, one exports logs to a third-party tool at high cost, and nobody can follow a payment across services when it fails. The monthly logging bill has doubled, yet the on-call engineers still say they "can't see anything". The architect must design a consistent observability approach that gives visibility, controls cost and supports good alerting.

## What you need to know

### The parts of Google Cloud Observability

- **Cloud Monitoring** collects metrics from Google Cloud services automatically, from applications (custom metrics, Prometheus metrics through Google Cloud Managed Service for Prometheus, OpenTelemetry) and from VMs with the **Ops Agent**. It provides dashboards, **uptime checks** from locations around the world, SLOs, and alerting.
- **Cloud Logging** ingests logs from services, applications and agents. The **Log Router** sends logs through **sinks** to log buckets, BigQuery, Pub/Sub or Cloud Storage, and **exclusion filters** drop logs you do not need. **Log Analytics** lets you query logs with SQL. **Log-based metrics** turn log patterns into metrics.
- **Cloud Trace** collects distributed traces and shows latency per span across services.
- **Cloud Profiler** continuously samples CPU and memory use of production code with low overhead, showing which functions consume resources.
- **Error Reporting** groups exceptions and highlights new errors.
- **OpenTelemetry** is the vendor-neutral standard for instrumenting code; Google Cloud accepts OpenTelemetry metrics, traces and logs.

### Profiling and benchmarking

**Profiling** finds where code spends CPU and memory in production. **Benchmarking** measures performance under controlled load to compare versions, machine types or configurations. Use both before scaling hardware: often a hot function, not the machine size, is the problem.

### Log cost and retention

Logging cost grows with ingestion volume and retention. Control it by:

- Excluding noisy, low-value logs (for example health check access logs) with exclusion filters.
- Sampling verbose debug logs.
- Routing long-term audit logs to buckets with appropriate retention, and analytics copies to BigQuery only where needed.
- Setting retention per bucket rather than keeping everything for the maximum.

### Alerting strategies

| Strategy | Use |
|---|---|
| Symptom-based alerts on SLO burn rate | Paging on-call when users are affected |
| Threshold alerts on saturation (CPU, memory, connections, quota use) | Warning before limits are hit |
| Absence alerts (no data, heartbeat missing) | Detect stopped jobs or broken pipelines |
| Uptime checks from several locations | External view of availability |
| Log-based alerts | Specific critical events (security, payment failures) |

Route alerts by severity: pages for user impact, tickets for slow problems, dashboards for information. Include runbook links in alert documentation. Review noisy alerts monthly.

### Observability as code

Define dashboards, alert policies, uptime checks, SLOs and log sinks in Terraform alongside the service, so every environment gets the same observability, changes are reviewed, and a new service starts with a working baseline instead of an empty dashboard. Store alert documentation (what the alert means, first checks, runbook link) in the alert policy itself so it appears in the notification.

## How it works in practice

The architect's observability standard:

1. **Instrumentation**: every service uses OpenTelemetry SDKs for traces and metrics, JSON structured logs with `trace` and `spanId` fields so logs link to traces, and a standard set of labels (service, version, region, team).
2. **Metrics**: Managed Service for Prometheus collects application metrics on GKE; Cloud Run services export OpenTelemetry metrics; the Ops Agent runs on the few VMs.
3. **Dashboards**: one per user flow (payment, onboarding) showing the four golden signals for every service in the path, plus SLO status.
4. **Logs**: a central log bucket per environment with 30-day retention for application logs; audit logs routed to a locked bucket with 400-day retention; exclusion filters for health check and load balancer success logs, which cut ingestion by 45 percent; the third-party export is replaced by Log Analytics.

```bash
gcloud logging sinks update _Default --project=pay-prod \
  --add-exclusion=name=healthchecks,filter='httpRequest.requestUrl:"/healthz" AND httpRequest.status=200'
```

5. **Profiling**: Cloud Profiler enabled for the payment services; it shows 30 percent of CPU in JSON serialization of a large object, which a code change halves.
6. **Alerting**: SLO burn-rate pages for each flow, saturation warnings for database connections and Pub/Sub backlog age, heartbeat alerts for nightly reconciliation jobs, and uptime checks from three continents.

On-call engineers can now open a failed payment's trace from an error log line and see which service and which call failed.

### Correlating signals

The value of observability comes from moving between signals quickly: from an alert to the dashboard of the affected flow, from a spike on the dashboard to the logs of that service and time window, from an error log line to its trace, and from a slow span to the profile of the code behind it. Use consistent labels and trace IDs so these jumps work, and train on-call engineers on the path with exercises.

## Common pitfalls

- **Default metrics only.** They show infrastructure, not user experience. Add application and SLO metrics.
- **Logs without trace IDs.** Requests cannot be followed across services. Correlate logs with traces.
- **Keeping every log for a long time.** Costs grow with little value. Exclude noise and set retention per bucket.
- **Paging on causes instead of symptoms.** Pages fire for issues users do not notice. Page on SLO burn.
- **No heartbeat alerts for batch jobs.** A stopped job is silent. Alert on missing completions.
- **Scaling hardware before profiling.** The bottleneck may be code. Profile first.

- **Dashboards nobody opens.** Too many generic dashboards hide the useful ones. Build a few per user flow and delete unused ones.
- **Different label names per team.** Queries across services fail. Agree on standard labels for service, version, region and team.

## Exam focus

- Use Cloud Monitoring, Cloud Logging, Cloud Trace, Cloud Profiler, Error Reporting and OpenTelemetry.
- Design log routing, exclusions, retention and Log Analytics for visibility and cost.
- Use profiling and benchmarking to find performance problems.
- Choose alerting strategies: SLO burn rate, saturation, absence, uptime, log-based.

## Summary

- Google Cloud Observability covers metrics, logs, traces, profiles and errors.
- Instrument with OpenTelemetry and correlate logs with traces.
- Control logging cost with exclusions, routing and retention.
- Profile and benchmark before adding resources.
- Page on user-facing symptoms; send the rest to tickets and dashboards.
- Define dashboards, alerts, uptime checks and SLOs as code, with standard labels across teams, so every service starts with the same baseline.
- Store alert documentation in the alert policy itself.
