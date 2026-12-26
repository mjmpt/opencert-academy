---
id: prom-l-006
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-observability-push-pull
lang: en
title: Choosing pull and push collection patterns
summary: Choose direct scraping for long-lived targets and use Pushgateway narrowly for short-lived batch jobs.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Overview (Prometheus)
  checked: '2026-12-13'
  expect:
  - time series collection happens via a pull model over HTTP
  - targets are discovered via service discovery or static configuration
- url: https://prometheus.io/docs/instrumenting/pushing/
  title: Pushing metrics (Prometheus)
  checked: '2026-12-13'
  expect:
  - monitor components which cannot be scraped
  - short-lived service-level batch jobs
  - intermediary job which Prometheus can scrape
- url: https://prometheus.io/docs/prometheus/latest/configuration/configuration/
  title: Configuration (Prometheus)
  checked: '2026-12-13'
  expect:
  - configuration file defines everything related to scraping jobs and their instances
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
A university runs long-lived web services and nightly reconciliation jobs. Prometheus discovers the web targets, but a completed job exits before the next scrape. An administrator proposes that every service push metrics to a shared endpoint. The monitoring lead needs to select a collection pattern that preserves target health visibility and avoids turning the intermediary into a permanent metrics store.
:::

## What you need to know

### Pull means the monitoring server initiates collection

In the standard Prometheus model, the server periodically sends an HTTP request to each configured target and reads its metrics exposition. The target does not need to know where the Prometheus server is; it needs to make its metrics endpoint reachable from the scraper. A scrape configuration identifies jobs and instances, and service discovery or static configuration supplies target addresses.

This direction has an operational advantage: Prometheus controls when it collects, and its target health information can distinguish a successful scrape from a failed or missing endpoint. A service that becomes unreachable can be visible as a scrape failure. The target does not need credentials or client logic to locate and send data to every monitoring server. Network policy still matters: the scraper needs a permitted route to the endpoint, and the endpoint should not be exposed broadly without appropriate controls.

Pull is a collection pattern, not a claim that the application is queried continuously. Scrapes occur at configured intervals. A scrape is a point-in-time read of the endpoint's current exposition. A transient failure can leave gaps, and scrape cadence affects how quickly changes appear in the time series. Choose intervals and timeouts in line with operational needs and server capacity rather than assuming every change is captured.

### Pushgateway is a limited bridge for short-lived jobs

A batch process that runs briefly may finish between ordinary scrape times. Prometheus documentation describes the Pushgateway as an intermediary that allows short-lived service-level batch jobs to push time series to a gateway, which Prometheus then scrapes. The gateway makes the metrics endpoint persist long enough to be scraped after the originating process exits.

This exception does not replace Prometheus's normal pull model. Prometheus still scrapes the gateway. The gateway is not intended as a general-purpose way to push every application metric or as a durable store for all services. Long-lived applications should normally expose metrics for Prometheus to scrape directly. For a one-off or service-level batch result, evaluate whether pushing a concise success, failure, or duration metric is justified and define how stale data will be handled.

Pushed series have lifecycle implications. A job that keeps publishing changing grouping identities can leave old series in the gateway unless the job lifecycle and deletion behavior are managed. Use stable grouping labels, avoid putting run IDs or timestamps into labels, and make ownership of cleanup explicit. If the requirement is to record every individual event reliably, a metrics gateway is not a substitute for an event store or job ledger.

### Reachability and discovery decide whether pull works

Pull requires the Prometheus server to reach a target endpoint. In a private network, firewall rules, routing, DNS, and service discovery must agree. A target that moves can be tracked through supported discovery or an updated static target list. When a scrape fails, inspect target status, address resolution, TLS or authentication configuration, and the endpoint response before changing collection direction.

Push can appear simpler when workloads sit behind a network boundary, but it moves responsibility to the producer and creates another endpoint that needs protection and maintenance. Before choosing it, assess whether the scrape path can be repaired through network design or discovery. A shared push endpoint can become a concentration point, and it may hide the identity and availability of individual producers compared with direct scraping.

### Compare the patterns

| Pattern | Data flow | Fits best | Operational consideration |
|---|---|---|---|
| Direct scrape | Prometheus requests target endpoint | Long-lived services and exporters | Requires scraper-to-target reachability and discovery |
| Pushgateway then scrape | Job pushes to gateway; Prometheus scrapes gateway | Short-lived service-level batch jobs | Requires stable grouping and lifecycle cleanup |
| Application sends to a general metrics receiver | Producer sends data to another system | Depends on that system's ingestion design | Not the standard Prometheus pull workflow |

### Collection direction does not define metric meaning

The metric type should match the measured quantity regardless of transport. A completed-job count is cumulative and is generally represented as a counter. A current queue depth is a value that can rise and fall, so it is a gauge. A job duration may be observed as a distribution when the instrumentation and backend support that pattern. Do not encode each run as a new label value to create a per-run time series.

Likewise, a successful scrape does not prove that the application is healthy. It only indicates that Prometheus could retrieve metrics. A service can expose metrics while returning errors to users. Use application health signals and alerts that represent the failure users care about. For batch jobs, publish a result that can be interpreted after the process ends and alert on age or missing completion through a suitable design.

## How it works in practice

The university keeps direct scraping for the web service. Its configuration uses a job and target label so dashboard queries can distinguish the service from the nightly task:

```yaml
scrape_configs:
  - job_name: "campus-web"
    static_configs:
      - targets: ["web-01.internal:9090", "web-02.internal:9090"]
```

In production, the team can replace static targets with a supported discovery mechanism as its environment changes. It confirms from Prometheus's target view that each instance is discovered and scrapes successfully. If one target disappears, the team checks the target state and network path instead of having the application push around a broken discovery setup.

For the nightly job, the team first decides which service-level facts need monitoring: whether the most recent run succeeded and how long runs take. It avoids per-record metrics and unique run labels. If it uses Pushgateway, the job publishes a concise metric to a stable grouping key, and Prometheus scrapes the gateway. The runbook states who owns deletion and how stale success data is distinguished from a current run. If the job is long-lived enough to expose an endpoint during the scrape interval, direct scraping is simpler and preferred.

During a test, the engineer stops one web target and confirms that the target becomes unavailable in Prometheus while the other instance remains visible. The engineer then executes a short test job, checks that the gateway has the expected service-level result, and confirms that Prometheus scrapes the gateway. Finally, the team tests cleanup and failure reporting. A green scrape of the gateway alone is not treated as proof that the batch run succeeded; the published job result must be inspected.

:::predict A nightly report job finishes in 20 seconds, while Prometheus scrapes every minute. The job output says success, but the metrics target list has no job endpoint. A long-running API in the same environment is scrapeable. Which collection pattern fits each workload, and what should be verified before closing the alert?
Keep the long-running API on direct scraping. For the short-lived service-level report job, consider a Pushgateway bridge if its completion and duration are useful monitoring signals. Prometheus still has to scrape the gateway, so verify both the job publication and gateway target scrape. Use stable grouping identity, define cleanup ownership, and avoid run IDs as labels. Confirm that the published result reflects the completed run rather than merely a successful push. If reliable per-run history is required, use a job ledger or event system designed for that purpose. The absent target is expected for a process that exits before a scrape; it is not evidence that the API needs to push its metrics.
:::

:::warning Common pitfalls
- **Pushing every application's metrics to one gateway.** Keep long-lived services directly scrapeable where possible.
- **Assuming the job's push means Prometheus has collected the data.** Prometheus still needs to scrape the gateway.
- **Using run IDs as grouping labels.** Prefer stable identity to prevent accumulating one series per execution.
- **Treating Pushgateway as durable event storage.** Use a system designed to retain individual events or job records.
- **Ignoring endpoint reachability.** Check routing, firewall rules, discovery, and endpoint response for pull failures.
- **Equating scrape success with application success.** Monitor user-facing behavior and job outcomes separately.
:::

:::exam-lens Exam focus
- Describe Prometheus's normal pull-based collection over HTTP.
- Explain that the Pushgateway is an intermediary for short-lived service-level batch jobs.
- Distinguish the job's push to the gateway from Prometheus's scrape of the gateway.
- Select a collection pattern based on target lifetime, reachability, and lifecycle ownership.
:::

## Summary

- Prometheus normally initiates HTTP scrapes of configured or discovered targets.
- Pull collection makes target reachability and scrape status visible to the server.
- Pushgateway supports short-lived service-level batch jobs; Prometheus still scrapes it.
- Stable grouping and cleanup matter when a gateway holds pushed job metrics.
- Metrics collection does not replace application health checks or durable event records.
