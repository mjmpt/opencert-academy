---
id: cdl-l-6.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.2]
lang: en
title: "\"Modern operations: observability, reliability, resilience, golden signals and SRE\""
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
    checked: 2026-11-24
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

## Scenario

A food delivery app goes down for 40 minutes on a Saturday evening, its busiest hour. Customers complain on social media. The on-call engineer spent the first 25 minutes just finding which service had failed, because logs were on separate servers and nobody had a dashboard. In the post-incident review, the VP of engineering writes three actions: "See problems before customers do. Agree how reliable we must be. Design so one failure does not stop orders."

## What you need to know

### Google Cloud Observability

**Google Cloud Observability** (formerly called the operations suite) is the set of tools for watching and understanding systems running on Google Cloud and elsewhere:

- **Cloud Monitoring**: collects metrics, shows dashboards, and sends alerts when a condition is met, such as error rate above 2% for five minutes. It also supports uptime checks and service monitoring with SLOs.
- **Cloud Logging**: collects, stores, searches and analyzes logs from Google Cloud services and applications in one place.
- **Cloud Trace**: follows requests across services and shows where time is spent, so you can find latency bottlenecks.
- **Cloud Profiler**: continuously samples CPU and memory use of running applications with low overhead, showing which code uses the most resources.
- **Error Reporting**: groups application errors and crashes, counts them and notifies the team when new errors appear.

| Tool | Question it answers |
|---|---|
| Cloud Monitoring | Is the system healthy right now? Should someone be paged? |
| Cloud Logging | What exactly happened, and when? |
| Cloud Trace | Where is the request slow? |
| Cloud Profiler | Which code uses the most CPU or memory? |
| Error Reporting | Which errors are new or growing? |

Modernizing operations means moving from checking individual servers by hand to central, automated observability.

### Core operations terms

- **Operational excellence**: running and improving systems efficiently, with automation, clear processes and learning from incidents.
- **Reliability**: the ability of a system to perform its intended function consistently, as users expect.
- **High availability**: designing a system to stay accessible with minimal downtime, usually by removing single points of failure.

### Designing resilient infrastructure and processes

- **Redundancy**: duplicate critical components, such as running instances in several zones, so one failure is covered.
- **Replication**: keep copies of data in more than one place, such as a database replica in another zone or region.
- **Scalable infrastructure**: autoscaling and load balancing so the system handles spikes instead of falling over.
- **Backups**: regular, tested copies of data kept separately, so you can recover from deletion, corruption or ransomware. Replication alone copies mistakes too.

Processes matter as much as infrastructure: runbooks, on-call rotations, incident reviews without blame, and practicing recovery.

### Measuring performance and reliability: the four golden signals

Google's SRE practice recommends four signals for any user-facing service:

- **Latency**: how long requests take. Track slow successful requests and slow errors separately.
- **Traffic**: how much demand the system gets, such as requests per second.
- **Errors**: the rate of failed requests.
- **Saturation**: how full the system is, such as CPU, memory or queue depth near its limit.

If you can watch only four things, watch these.

### DevOps and Site Reliability Engineering

**DevOps** is a culture and set of practices that brings development and operations together to deliver changes quickly and reliably. **Site Reliability Engineering (SRE)** is Google's way of running production: it applies software engineering to operations problems and uses measurable reliability targets.

- **Service level indicator (SLI)**: a measurement of performance, such as the percentage of order requests that succeed within 500 ms.
- **Service level objective (SLO)**: the target for an SLI over a period, such as 99.9% of requests good over 30 days. A useful SLO is below 100%, because the gap defines the **error budget**: the amount of unreliability you accept. While budget remains, teams ship features; when it runs out, they focus on reliability.
- **Service level agreement (SLA)**: a contract with customers that states the promised level of service and the consequences, such as credits, if it is missed. SLAs are usually looser than internal SLOs, so the team gets warning before breaking a promise.

| Term | What it is | Audience |
|---|---|---|
| SLI | The measured value | Engineering |
| SLO | The internal target | Engineering and product |
| SLA | The contractual promise with consequences | Customers and legal |

## How it works in practice

The engineering team writes its new reliability plan.

```text
Service: order-api
SLI   good requests = HTTP 2xx and latency < 500 ms
SLO   99.9% good over rolling 30 days  (error budget = 0.1%, about 43 min)
SLA   99.5% monthly to restaurant partners, with service credits
Golden signal alerts (Cloud Monitoring)
  latency  p95 > 800 ms for 5 min      -> page on-call
  errors   5xx rate > 1% for 5 min      -> page on-call
  traffic  drop > 50% vs last week      -> page (possible outage upstream)
  saturation  CPU > 85% or queue depth high -> ticket, scale review
Tools
  logs from all services in Cloud Logging, saved queries per service
  Cloud Trace on checkout path; Error Reporting notifies on new errors
  Cloud Profiler on order-api to find hot code paths
Resilience
  order-api in 3 zones behind a load balancer, autoscaling on
  database with a standby in another zone; daily backups, restore tested monthly
Process
  blameless review within 48 h of any page; runbook per alert
```

### The next incident

A month later, latency on the payment step rises. An alert pages the on-call engineer within five minutes. Cloud Trace shows the delay is in a call to an external payment provider. The team switches to a backup provider using the runbook. Total customer impact: eight minutes, inside the error budget.

### Using the error budget

The 40-minute outage had consumed most of the month's budget, so the team spent the next sprint on reliability work. When the budget recovers, feature work resumes. The SLO turns "how reliable is reliable enough?" into a number everyone agreed on.

## Common pitfalls

- **Aiming for 100% reliability.** It is unrealistic and blocks change; set an SLO below 100% with an error budget.
- **Confusing SLO and SLA.** The SLO is the internal target; the SLA is the contract with consequences.
- **Treating replication as backup.** Replicas copy deletions and corruption; keep separate backups.
- **Alerting on everything.** Too many alerts hide real problems; alert on golden signals and SLOs.
- **Logs on individual servers.** Centralize logs so they can be searched during an incident.
- **Skipping restore tests.** A backup that has never been restored may not work.

## Exam focus

- Describe Google Cloud Observability: Cloud Monitoring, Cloud Logging, Cloud Trace, Cloud Profiler and Error Reporting.
- Define operational excellence, reliability and high availability.
- Recognize resilient design: redundancy, replication, scalable infrastructure and backups.
- Name the four golden signals: latency, traffic, errors, saturation.
- Distinguish SLI, SLO and SLA, and explain the error budget.

## Summary

- Observability tools show health, logs, traces, profiles and errors in one place.
- Reliability and high availability come from removing single points of failure.
- Resilience uses redundancy, replication, autoscaling and tested backups.
- The golden signals are latency, traffic, errors and saturation.
- SLIs measure, SLOs set targets, SLAs promise customers.
- Error budgets balance feature speed against reliability.
