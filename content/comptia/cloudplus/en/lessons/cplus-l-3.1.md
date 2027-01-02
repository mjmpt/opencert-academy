---
id: cplus-l-3.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-3.1]
lang: en
title: "Logs, metrics and traces: observability that answers questions"
summary: "Separates logs, metrics and traces by the question each one answers, then shows how collection, aggregation, retention and alert routing decide what an operator can prove during an incident."
origin: ai-draft
sources:
  - url: https://opentelemetry.io/docs/what-is-opentelemetry/
    title: "What is OpenTelemetry (OpenTelemetry)"
    checked: 2027-01-02
    expect:
      - "opentelemetry is: an observability framework and toolkit designed to facilitate the generation export collection of telemetry data such as traces , metrics , and logs ."
      - "that is, the code must emit traces , metrics , or logs ."
  - url: https://learn.microsoft.com/en-us/azure/azure-monitor/overview
    title: "Azure Monitor overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "log analytics workspaces collect log and trace data, which can be analyzed with kusto query language (kql)."
      - "use the azure monitor agent (ama) installed on your virtual machines and servers to collect logs and metrics according to your data collection rules."
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch (AWS)"
    checked: 2027-01-02
    expect:
      - "you can set up alarms that continuously monitor cloudwatch metrics against user-defined thresholds."
      - "opentelemetry support amazon cloudwatch provides native otlp endpoints for ingesting metrics, logs, and traces using the opentelemetry standard."
  - url: https://prometheus.io/docs/introduction/overview/
    title: "Overview (Prometheus)"
    checked: 2027-01-02
    expect:
      - "prometheus collects and stores its metrics as time series data, i.e."
      - "the term time series refers to the recording of changes over time."
  - url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
    title: "What is AWS X-Ray (AWS)"
    checked: 2027-01-02
    expect:
      - "x-ray uses trace data from the aws resources that power your cloud applications to generate a detailed trace map ."
      - "instead of sending trace data directly to x-ray, each client sdk sends json segment documents to a daemon process listening for udp traffic."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Brightwell Ticketing flash sale

At 09:00 on a Friday, Brightwell Ticketing releases 4,000 seats for a summer festival. Checkout slows, the support queue fills, and three engineers open three dashboards that disagree about the error rate. One has metrics, one has application logs, and none of the three can follow a single failed purchase through the payment call and back. The incident closes at 09:40. The review asks a narrower question than the argument in the room: one purchase took nine seconds, so where did those nine seconds go, and which signal would have shown it before a customer did?

:::

## Three signals answer three different questions

Observability is the ability to work out a system's internal state from what it produces. The OpenTelemetry project states the same idea in operational terms: a system has to be instrumented, which means the application code emits telemetry, before any analysis is possible.

Each of the three signals answers a question the other two answer badly.

Metrics answer "how much, how many, and since when". A metric is a number with a timestamp and a small set of labels. Prometheus stores its data as time series, and its documentation defines the term as the recording of changes over time. Metrics are cheap per data point and blind to detail: a counter shows that 40 checkouts failed in five minutes and says nothing about which customer or which card.

Logs answer "what exactly happened here". A log line carries the payload: the stack trace, the tenant identifier, the response body from the payment gateway. Logs are detailed and volumetric. You pay for the bytes on the way in and for every day you keep them.

Traces answer "where in the path". One trace is a tree of spans, one span per call, each with a start time and a duration. X-Ray turns that data into a trace map that shows the client, the front end, and the back end services behind it. A trace map is the view for a latency question, because it puts the nine seconds on specific hops instead of on the service as a whole.

For the 09:00 release, the three signals would have told three different parts of one story. The metric shows the 95th percentile checkout time rising at 09:02. The log shows a connection pool timeout at 09:03. The trace splits one slow purchase into 0.4 seconds at the edge, 0.2 seconds in authentication, 8.2 seconds in the payment call, and 0.2 seconds writing the order, which sums to the nine seconds the customer saw.

## Instrument once and export to a backend

OpenTelemetry describes itself as a framework and toolkit for producing, collecting and exporting telemetry. It also states that it is not an observability backend: storage and visualization are left to other tools. That split is the useful part. Instrumentation is a decision you make once, in code or through an agent. The place where the data is stored is a decision you can change later, and during a migration the OpenTelemetry collector can receive data, process it, and export the same stream to two backends while you compare them.

The project's stated principles are that you own the data you generate and that one set of APIs and conventions covers every language. Its components run from a specification and the OpenTelemetry protocol to semantic conventions, language SDKs, automatic instrumentation that produces data without code changes, and the collector.

| Signal | Question it answers | What drives cost | Typical retention | Example |
|---|---|---|---|---|
| Metrics | Is the service healthy now, and how does it compare with last week? | Number of series and label combinations | Months, often at reduced resolution | Prometheus, CloudWatch metrics |
| Logs | What happened in this one request or on this one host? | Bytes ingested and bytes stored per day | Days for debug lines, longer for errors | Log Analytics workspace, CloudWatch Logs |
| Traces | Which call in the path spent the time? | Spans per request and sampling rate | Days, usually sampled | AWS X-Ray, OpenTelemetry spans |
| Alert events | Who was told, when, and what did they do? | Routing targets and notification volume | Long enough to review the response | Azure Monitor alerts, Grafana alerting |

Backends differ in how they hold the data, and that difference shows up in the query you can write. Azure Monitor keeps two workspace types: Log Analytics workspaces hold log and trace data and are queried with Kusto, while Azure Monitor workspaces hold Prometheus and OpenTelemetry metrics and are queried with PromQL. The names are similar, but the stores and query languages are not. CloudWatch accepts OpenTelemetry data through native OTLP endpoints for metrics, logs and traces and supports PromQL for querying OpenTelemetry metrics. Grafana sits above the store and queries metrics, logs and traces wherever they live.

## Retention and aggregation decide what you can prove later

Aggregation is where information is lost on purpose. A metric that averages CPU across forty instances cannot later tell you that one instance was pinned. A log line that was sampled out cannot be recovered. A trace that was dropped at the edge is gone.

Retention is the same trade with a price tag. Most teams keep three classes of data: high volume debug output for days, application errors for weeks or months, and audit or security records for as long as a regulator or a contract requires. Write those classes into the collection policy rather than leaving them to whoever last edited the agent configuration.

Here is what the volume looks like for one checkout service. It writes a 600 byte log line for every request, and it handles 50 requests per second:

```text
bytes_per_day = line_bytes x requests_per_second x seconds_per_day
              = 600 x 50 x 86,400
              = 2,592,000,000 bytes
              = 2.59 GB per day

30_day_retention = 2.59 GB x 30 = 77.8 GB

debug_lines_removed (90 percent of lines):
              2.59 GB x 0.10 = 0.259 GB per day
              0.259 GB x 30 = 7.8 GB over 30 days
```

Two numbers come out of that block. Keeping everything for 30 days stores 77.8 GB of a service that emits one line per request. Filtering the 90 percent of lines that are debug output leaves 7.8 GB, and the error lines an operator actually reads are still there.

Collection is where those decisions are enforced. The Azure Monitor agent installed on virtual machines and servers gathers logs and metrics according to data collection rules, so the counters and paths are a reviewed configuration rather than a habit on each host. The CloudWatch agent does the same job for EC2 fleets, and the agent configuration is versioned with the rest of the infrastructure.

## A trace is only as good as its context

A trace that stops at a service boundary is two half traces. The trace identifier has to travel in the request headers, which is what context propagation means, and a call that leaves over a message queue needs the identifier in the message attributes as well. When the identifier is missing, the payment span lands in a separate trace and the nine seconds disappear from the map.

X-Ray handles transport with a local daemon: client SDKs send JSON segment documents to a process that listens on UDP, and the daemon buffers segments in a queue before uploading them in batches. The daemon runs on Linux, Windows and macOS and ships with some managed platforms, which is why tracing there can be a configuration change rather than a code change.

Sampling is the second half of the problem. Recording every span of every request is expensive, and sampling decisions have consequences. A sampler at the edge decides before it knows whether the request will fail, so a one percent sample will lose almost every slow purchase. A sampler that waits until the request finishes can keep all errors and a fraction of successes. Either design works if the rule is written down, because the worst outcome is a team that believes it has full traces.

## Alerts need a person, a rule and a first step

An alert is a promise that someone will act. That promise has four parts: a condition, a severity, an owner, and a first diagnostic step. CloudWatch alarms compare metrics with thresholds you define, Azure Monitor alerts route through action groups and can use dynamic thresholds that adapt to a metric's normal pattern, and Grafana alerting sends notifications to targets such as PagerDuty, Slack or email. Prometheus adds alerting rules evaluated by its server, with Alertmanager handling grouping and delivery.

Triage is the work between the alert firing and the first fix: what to open, what to compare, and when to escalate.

:::exam-lens Signal first, then pipeline stage

The distinction here is between a signal and a stage of the pipeline that handles it. Decide from the question the operator needs answered: a count over time is a metric with a threshold, one specific request is a log, and a path across services is a trace. Then place the requirement on a stage: collection, storage, or alerting through a rule and a route. The common wrong turn is answering that an instrumentation library stores or visualizes data, when OpenTelemetry says it is not a backend. A second wrong turn is proposing longer retention when the requirement is that a named person receives a notification within minutes.

:::

:::warning A dashboard nobody had open

Brightwell's latency chart was correct all morning and no one was looking at it. A dashboard records an opinion about what matters. An alert records a commitment that a person will act, and a commitment needs a name attached to it. Write the threshold, the owner and the first diagnostic step before a rule goes live, and delete any rule that has no owner. A team that pages itself for every routine reading will start ignoring pages, and the next real nine second checkout will be lost in the noise.

:::

## Back to the 09:00 release

The trace for the slow purchase put 8.2 of the nine seconds inside the payment call. The log line at 09:03 named a connection pool timeout, and the metric showed the pool saturated from 09:02. Three signals, one incident, and a review that no longer argues about which dashboard is right.

The changes that followed were small: an alert on pool saturation owned by the payments team, debug lines filtered at the agent, error lines kept for 90 days, and a sampling rule that keeps every failed checkout. None of it made the release faster. All of it turned the next release into a question with an answer.
