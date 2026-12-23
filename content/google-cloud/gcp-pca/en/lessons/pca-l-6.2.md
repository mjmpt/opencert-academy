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
  - url: https://cloud.google.com/sdk/gcloud/reference/logging/read
    title: "gcloud logging read reference"
    checked: 2026-11-24
    expect: ["read log entries"]
  - url: https://cloud.google.com/logging/docs/view/logging-query-language
    title: "Cloud Logging query language"
    checked: 2026-11-24
    expect: ["resource.type"]
  - url: https://cloud.google.com/sdk/gcloud/reference/projects/get-iam-policy
    title: "gcloud projects get-iam-policy reference"
    checked: 2026-11-24
    expect: ["gets the IAM policy for a project"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Latency regression isolated rapidly via Cloud Trace and Logging
A fintech company runs 40 services on GKE and Cloud Run across two regions. Each team set up its own monitoring: some use only default metrics, one exports logs to a third-party tool at high cost, and nobody can follow a payment across services when it fails. The monthly logging bill has doubled, yet the on-call engineers still say they "can't see anything". The architect must design a consistent observability approach that gives visibility, controls cost and supports good alerting.
:::

## Use Cloud Monitoring, Logging, Trace, Profiler, and Error Reporting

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

The payment on-call ticket reports 503 responses from the `payments` namespace on `checkout-prod` in `pay-prod`. First check the direct project binding, then query a bounded 30-minute window by Kubernetes resource labels and the application's structured status field. A broad severity-only query can mix services and environments. The result is a simulated fixture, not a live incident record.

```oca-lab
{
  "id": "pca-l-6-2-obs-terminal",
  "type": "terminal",
  "title": "Check incident access and filter Cloud Logging",
  "prompt": "A payment API returned HTTP 503s in GKE. Confirm the direct project Logging Viewer binding and query only matching recent container errors in the incident project.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud, gcloud and Cloud Logging are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "cwd": "/home/architect",
  "tasks": [
    {
      "id": "iam",
      "prompt": "Check direct project IAM bindings for the on-call group. Confirm whether it has roles/logging.viewer before escalating an access issue.",
      "hint": "gcloud projects get-iam-policy pay-prod --flatten='bindings[]' --format=\"table(bindings.role,bindings.members)\"",
      "accept": [
        "^gcloud projects get-iam-policy pay-prod --flatten='bindings\\[\\]' --format=\\\"table\\(bindings\\.role,bindings\\.members\\)\\\"$"
      ],
      "success": "The direct project policy includes roles/logging.viewer for sre-team@example.com. This read does not include inherited organization or folder bindings.",
      "output": "ROLE                     MEMBERS\nroles/logging.viewer     ['group:sre-team@example.com']\nroles/monitoring.viewer  ['group:sre-team@example.com']",
      "diagnostics": [
        {
          "match": "^gcloud projects get-iam-policy pay-prod --format=.*$",
          "why": "Flatten the bindings array before formatting the table. Otherwise the role and member values can remain grouped instead of appearing as distinct mappings."
        },
        {
          "match": "^gcloud projects get-iam-policy prod-landing-01 .*$",
          "why": "The incident and log query are in pay-prod. A policy from a different project cannot establish direct access here."
        }
      ]
    },
    {
      "id": "logs",
      "prompt": "Query the last 30 minutes for ERROR-or-higher entries from the payments namespace on checkout-prod that report status 503. Scope the read to pay-prod and return at most ten entries.",
      "hint": "gcloud logging read 'resource.type=\"k8s_container\" AND resource.labels.cluster_name=\"checkout-prod\" AND resource.labels.namespace_name=\"payments\" AND severity>=ERROR AND jsonPayload.status=503' --project=pay-prod --freshness=30m --limit=10 --format=json",
      "accept": [
        "^gcloud logging read 'resource\\.type=\"k8s_container\" AND resource\\.labels\\.cluster_name=\"checkout-prod\" AND resource\\.labels\\.namespace_name=\"payments\" AND severity>=ERROR AND jsonPayload\\.status=503' --project=pay-prod --freshness=30m --limit=10 --format=json$"
      ],
      "success": "The scoped query returns the matching payment failures from the incident window. Use the timestamp, pod, and trace fields to continue correlation in Cloud Trace.",
      "output": "[\n  {\n    \"insertId\": \"a91f4b2d\",\n    \"jsonPayload\": {\n      \"attempt\": 3,\n      \"message\": \"payment provider request failed\",\n      \"status\": 503\n    },\n    \"logName\": \"projects/pay-prod/logs/stderr\",\n    \"resource\": {\n      \"labels\": {\n        \"cluster_name\": \"checkout-prod\",\n        \"container_name\": \"payment-api\",\n        \"location\": \"us-central1\",\n        \"namespace_name\": \"payments\",\n        \"pod_name\": \"payment-api-7c9f8d6b7f-q2m4x\"\n      },\n      \"type\": \"k8s_container\"\n    },\n    \"severity\": \"ERROR\",\n    \"timestamp\": \"2026-11-24T14:07:18.420Z\",\n    \"trace\": \"projects/pay-prod/traces/5d18ac3e9b7342f1a3b6c09f8a7d1120\"\n  }\n]",
      "diagnostics": [
        {
          "match": "^gcloud logging read 'severity>=ERROR' .*$",
          "why": "Severity alone is too broad for this incident and can mix unrelated services. Add the container resource, cluster, namespace, and application status fields."
        },
        {
          "match": "^gcloud logging read .+ --project=prod-landing-01 .*$",
          "why": "The payment incident is in pay-prod. Use the incident project explicitly so the query does not silently inspect another environment."
        },
        {
          "match": "^gcloud logging read .+ --project=pay-prod --freshness=1d .*$",
          "why": "A day-wide scan is unnecessary for this 30-minute incident window. Narrow freshness and keep the result bounded."
        }
      ]
    }
  ],
  "promptText": "incident-ops$",
  "hostTitle": "gcloud IAM and Cloud Logging incident lab",
  "envBadge": "Google Cloud CLI simulation",
  "welcome": "Simulated Cloud Shell. The incident clock is 2026-11-24 at 14:25 UTC. No real IAM or log data is used.",
  "helpText": "Use Hint for the supported command. The displayed project and output are simulated."
}
```

## Build golden-signal dashboards and burn-rate SLO alerts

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

Combine metrics for alerting, logs for detailed context, traces for cross-service bottlenecks, and profiles for CPU/memory hotspots inside application code.

:::predict What are the four SRE golden signals for monitoring user-facing services?
Latency, traffic, errors, and saturation.
:::

:::warning Avoid alerting on raw CPU utilization alone when user-facing SLOs remain healthy
- **Default metrics only.** They show infrastructure, not user experience. Add application and SLO metrics.
- **Logs without trace IDs.** Requests cannot be followed across services. Correlate logs with traces.
- **Keeping every log for a long time.** Costs grow with little value. Exclude noise and set retention per bucket.
- **Paging on causes instead of symptoms.** Pages fire for issues users do not notice. Page on SLO burn.
- **No heartbeat alerts for batch jobs.** A stopped job is silent. Alert on missing completions.
- **Scaling hardware before profiling.** The bottleneck may be code. Profile first.

- **Dashboards nobody opens.** Too many generic dashboards hide the useful ones. Build a few per user flow and delete unused ones.
- **Different label names per team.** Queries across services fail. Agree on standard labels for service, version, region and team.
:::

:::exam-lens Pick the right Google Cloud Observability tool for each symptom
- Use Cloud Monitoring, Cloud Logging, Cloud Trace, Cloud Profiler, Error Reporting and OpenTelemetry.
- Design log routing, exclusions, retention and Log Analytics for visibility and cost.
- Use profiling and benchmarking to find performance problems.
- Choose alerting strategies: SLO burn rate, saturation, absence, uptime, log-based.

Key takeaways:

- Google Cloud Observability covers metrics, logs, traces, profiles and errors.
- Instrument with OpenTelemetry and correlate logs with traces.
- Control logging cost with exclusions, routing and retention.
- Profile and benchmark before adding resources.
- Page on user-facing symptoms; send the rest to tickets and dashboards.
- Define dashboards, alerts, uptime checks and SLOs as code, with standard labels across teams, so every service starts with the same baseline.
- Store alert documentation in the alert policy itself.
:::
