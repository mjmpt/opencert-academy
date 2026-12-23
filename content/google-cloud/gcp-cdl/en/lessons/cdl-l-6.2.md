---
id: cdl-l-6.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.2]
lang: en
title: "Modern operations: observability, reliability, resilience, golden signals and SRE"
summary: "Google Cloud Observability tools, operational excellence, reliability and high availability, how to design resilient infrastructure and processes, the four golden signals, and SLIs, SLOs and SLAs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/stackdriver/docs
    title: "Google Cloud Observability documentation"
    checked: 2026-11-24
    expect: ["Observability"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Logging"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://cloud.google.com/profiler/docs/about-profiler
    title: "About Cloud Profiler (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Profiler"]
  - url: https://cloud.google.com/stackdriver/docs/solutions/slo-monitoring
    title: "Concepts in service monitoring (Google Cloud Observability documentation)"
    checked: 2026-12-23
    expect: ["slo", "error budget"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: Reliability pillar (Google Cloud)"
    checked: 2026-11-24
    expect: ["reliability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Forty-minute Saturday outage at peak dinner hour
A food-delivery application suffers a 40-minute outage during peak Saturday dinner traffic, igniting customer complaints online. The on-call engineer spent the first 25 minutes simply hunting down *which* microservice broke because logs sat scattered across separate VMs with zero shared dashboard. Following the incident, the VP of Engineering mandates three concrete goals: detect issues before customers tweet, set agreed reliability targets, and engineer services so a single failure never halts orders.
:::

## Google Cloud Observability: five complementary tools

**Google Cloud Observability** consolidates metrics, logs, traces, profiles, and errors into one unified operations platform:

| Observability tool | Diagnostic question answered | Practical incident use |
|---|---|---|
| **Cloud Monitoring** | Is the service healthy right now? Should we page? | Dashboards, uptime checks, **SLO alerting** |
| **Cloud Logging** | What exact event occurred, and when? | Centralized searchable logs across all services |
| **Cloud Trace** | *Where* inside distributed calls is latency hiding? | Pinpointing slow external payment API hop |
| **Cloud Profiler** | Which code functions burn CPU or memory? | Continuous low-overhead hotspot optimization |
| **Error Reporting** | Which crashes are brand new or spiking? | Grouping stack traces and alerting regressions |

## Reliability, resilience, and the four golden signals

**Operational excellence** improves systems continuously through automation, clean runbooks, and blameless post-incident learning. **Reliability** means delivering expected user functionality consistently; **high availability** minimizes downtime by removing single points of failure.

Four technical patterns build resilient infrastructure: **redundancy** (running across multiple zones), **replication** (maintaining standby copies across zones or regions), **scalable infrastructure** (load balancing + autoscaling absorbing bursts), and **tested separate backups** (surviving deletions, corruption, or ransomware where replication copies mistakes too).

Google's **Site Reliability Engineering (SRE)** practice measures user-facing services using **four golden signals**:

- **Latency**: duration required to serve requests (track successful vs. failed request latency separately).
- **Traffic**: volume of incoming demand (requests per second, concurrent checkouts).
- **Errors**: proportion of failed requests (HTTP 5xx, timeouts, wrong payloads).
- **Saturation**: how close a critical resource sits to its limit (CPU, memory, disk I/O, queue depth).

## DevOps, SRE, SLIs, SLOs, SLAs, and error budgets

**DevOps** aligns development and operations around rapid, reliable delivery; **SRE** applies software engineering directly to operations problems using explicit quantitative reliability agreements:

| Term | Plain-language meaning | Primary audience | Delivery example |
|---|---|---|---|
| **SLI** (Indicator) | Quantitative measurement of service health | Engineering | `%` of HTTP 2xx order calls finishing `< 500 ms` |
| **SLO** (Objective) | Internal reliability target over a rolling window | Engineering + product | 99.9% of eligible order requests meet the indicator over the latest 30 days |
| **SLA** (Agreement) | External **customer contract** with remedies/credits | Customers + legal | 99.5% of eligible order requests meet the same indicator over 30 days |

Setting an SLO intentionally **below 100%** defines the **error budget** (the acceptable slice of downtime or failed calls, e.g., `0.1%`). While budget remains, teams ship new product features rapidly; once major outages burn the budget dry, engineering pauses risky launches and invests directly in reliability fixes.

## Using observability tools together during live incidents

In real production outages, engineers rarely open just one telemetry pane. Each **Google Cloud Observability** service answers the next logical triage question rapidly:

1. **Cloud Monitoring** triggers the initial alert when a **golden signal** or **SLO burn rate** crosses threshold, confirming real customer impact and paging the on-call engineer.
2. **Error Reporting** clusters thousands of identical stack traces immediately, revealing whether a single new exception spiked right after the latest deployment.
3. **Cloud Trace** maps distributed request timing across microservices, databases, and external APIs so responders pinpoint *which exact hop* added seconds of latency.
4. **Cloud Logging** supplies exact structured event payloads, request IDs, and IAM audit context needed to confirm root cause.
5. **Cloud Profiler** runs continuously at low overhead to spot hidden CPU-heavy loops or memory leaks driving slowness and inflated cloud bills during peak hours.

Moving logs off individual VMs into centralized **Cloud Logging** saves precious incident minutes because engineers query every service simultaneously from one console instead of SSH-ing into dozens of separate servers.

## Designing resilience into both architecture and team culture

Technical redundancy handles hardware faults: spreading stateless compute across **multiple zones** survives single-zone failures, replicating databases across **zones or regions** protects availability, and combining **Cloud Load Balancing with autoscaling** absorbs sudden traffic surges smoothly. Yet **replication alone never replaces backups**: if an engineer runs an accidental `DROP TABLE` or ransomware corrupts live rows, synchronous replicas copy the mistake immediately. Always maintain separate, automated, **periodically restore-tested backups**.

Equally critical are **operational processes**: concise **runbooks** linked directly inside every paging alert (telling sleepy 03:00 on-call responders exact mitigation commands), sustainable **on-call rotations**, controlled **staged rollouts** (canary/blue-green releases), and **blameless post-incident reviews** focused strictly on systemic improvements (better alerts, safer defaults, missing retries) rather than pointing fingers at individuals.

## Understanding why error budgets align product and engineering

Use the same unit for the indicator and the budget. A time-based availability target of 99.9% over 30 days could permit about 43 minutes of downtime. A request-based target of 99.9% allows 0.1% of eligible requests to miss the indicator. Traffic is rarely constant, so eight minutes during a peak may consume more of that request budget than a longer breach overnight. Agree on the response before the window runs out of budget.

Documenting one shared **reliability dashboard** visible to engineering, product, and executive leadership removes guesswork during weekly release planning. Everyone sees live **SLI trends**, remaining **30-day error budget**, active **golden-signal alerts**, and open follow-up items from recent **blameless post-incident reviews** inside one calm operational view. Pairing shared visibility with quarterly failover drills and scheduled runbook refreshes turns **operational excellence** into a durable competitive advantage supporting faster, safer product releases year round.

## Rebuilding `order-api` observability and resilience

```text
Service: order-api
  SLI:  Eligible order requests returning HTTP 2xx in < 500 ms / all eligible order requests
  SLO:  At least 99.9% meet that indicator over the latest 30 days
  SLA:  At least 99.5% meet the same indicator over 30 days

Golden signal alerting (Cloud Monitoring):
  Latency    p95 > 800 ms for 5 min     -> page on-call
  Errors     5xx > 1% for 5 min         -> page on-call
  Traffic    drop > 50% vs. last week   -> page on-call (possible upstream outage)
  Saturation CPU > 85% or deep queue    -> ticket for scaling review

Resilience:
  3-zone load-balanced deployment with autoscaling; standby DB + tested daily backups
  Blameless post-incident review within 48 hours of every page
```

One month later, payment latency rose. An alert paged the on-call engineer, **Cloud Trace** identified the slow payment provider, and the engineer switched to the fallback provider. The incident lasted eight minutes and added 800 slow or failed orders. The rolling window contained 2,000,000 eligible requests, so the 99.9% SLO allowed 2,000 misses. With 1,000 misses already recorded, this incident left room for 200 more. Record both the incident duration and the affected request count. Only the request count enters this error budget.

:::predict A product owner asks to set the internal SLO to 100.0% uptime and match the external SLA exactly to the SLO. Why do SRE teams avoid both choices?
**100% reliability is impossible and halts feature velocity** because every release carries risk. And **keeping the SLA looser than the internal SLO** gives engineering an early warning buffer to fix problems before triggering contractual financial penalties.
:::

:::warning Alerting on noisy metrics hides real customer outages
Page on-call engineers strictly on **user-impacting golden signals and SLO burn rates**, never minor background CPU blips. And never skip **monthly restore tests** for backups; untested backups routinely fail when needed most.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-6.2
Distinguish all five **Google Cloud Observability** tools (**Monitoring, Logging, Trace, Profiler, Error Reporting**), name the **four golden signals** (**latency, traffic, errors, saturation**), contrast **SLI, SLO, SLA**, and explain how **error budgets** balance feature speed against reliability.
:::
