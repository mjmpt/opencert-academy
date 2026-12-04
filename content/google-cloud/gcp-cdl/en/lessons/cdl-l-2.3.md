---
id: cdl-l-2.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.3]
lang: en
title: "\"Smart analytics and streaming: Looker, BigQuery, Pub/Sub, Dataflow and Managed Service for Apache Spark\""
summary: "How Looker brings governed data to every team, why real-time streaming analytics matters, and which Google Cloud products build modern data pipelines."
origin: ai-draft
sources:
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker", "LookML"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "What is Pub/Sub? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Pub/Sub", "asynchronous"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apache Beam", "streaming"]
  - url: https://cloud.google.com/dataproc/docs/concepts/overview
    title: "Managed Service for Apache Spark on clusters overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["managed service for apache spark"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A ride-sharing company sees surge pricing errors on Friday nights. Drivers complain that the app showed high demand in one district when riders were actually in another. The cause is simple: demand reports are built once a night from yesterday's data. Meanwhile, managers in each city email the data team for custom spreadsheets, and the team has a three-week backlog. The head of operations writes to the CDO: "We need live demand data, and city managers must answer their own questions."

Two ideas solve this: **streaming analytics** for live data, and **business intelligence (BI)** that anyone can use safely.

## What you need to know

### Looker and the democratization of data

**Looker** is Google Cloud's business intelligence platform. Its core idea is a **semantic layer**, written in a modeling language called **LookML**. Data experts define business metrics once, such as "active rider" or "completed trip", and Looker generates the SQL for each question.

Democratizing data means more people can explore and use data without writing SQL or waiting for the data team. Looker does this while keeping everyone on the same definitions. A city manager filters trips by district and hour; the number matches what finance sees, because both use the same model.

### BigQuery plus Looker

Looker queries data where it lives, so with BigQuery it reads the warehouse directly instead of copying extracts. The exam guide highlights three values:

+ **Real-time reports and dashboards** on fresh data in BigQuery.
- **Self-service exploration** for business users on governed metrics.
- **Integrating data into workflows**, such as scheduled deliveries, alerts when a metric crosses a threshold, or embedding insights in other applications.

### Why real-time streaming matters

Batch processing collects data and processes it later, for example every night. **Streaming** processes events continuously as they arrive. Many decisions lose value with every minute of delay:

+ Pricing and demand balancing in ride sharing or retail.
- Fraud detection on card payments.
- Monitoring machines and sensors to prevent failures.
- Personalizing an offer while the customer is still in the app.

Real-time analytics lets a business react while the event still matters.

### Products that modernize data pipelines

+ **Pub/Sub** is an asynchronous, scalable messaging service. Producers (such as the rider app) publish event messages to a topic; subscribers receive them. It decouples systems, so the app does not wait for downstream processing, and it absorbs spikes.
- **Dataflow** is a fully managed service for stream and batch data processing, built on the open source **Apache Beam** model. It cleans, enriches, aggregates and windows events, then writes results to stores such as BigQuery. It scales workers automatically.
- **Managed Service for Apache Spark** runs Apache Spark and related open source tools (such as Hadoop) as a managed service. It fits teams that already have Spark jobs and want to move them without rewriting, or that need the Spark ecosystem for data processing and machine learning. (This service was formerly named Dataproc.)
- **BigQuery** stores and analyzes the results, including data streamed in continuously.

| Product | Role in the pipeline | Choose it when |
|---|---|---|
| Pub/Sub | Ingest and deliver event messages | Many producers send events; you need decoupling |
| Dataflow | Process streams and batches (Apache Beam) | You need managed, autoscaling transformation |
| Managed Service for Apache Spark | Run Spark and Hadoop workloads | Existing Spark code or Spark skills |
| BigQuery | Store and analyze | SQL analysis on large, fresh data |
| Looker | Model, visualize, share | Governed self-service BI and dashboards |

### Batch and streaming side by side

Streaming does not replace batch everywhere. Monthly finance reports, yearly tax summaries and the training of large models can run in batch, because nobody needs the answer within seconds and batch jobs are often cheaper. A good design asks one question per use case: how fast does the value of this answer fall? If the answer is "within minutes", stream it. If the answer is "it can wait until tomorrow", batch is fine. Dataflow helps here because the same Apache Beam pipeline model works for both modes, so a team does not have to learn two tools.

### Who uses what

Data engineers build and run the pipelines with Pub/Sub, Dataflow and Managed Service for Apache Spark. Analysts and data modelers write the LookML that defines shared metrics. Business users open Looker dashboards and explores, set alerts and schedule reports. Executives see the same numbers in their weekly review. Each group works at its own level, and all of them read from the same governed data in BigQuery. That is what the exam means by smart analytics adding value across the business.

## How it works in practice

The data team designs a live demand pipeline.

```text
Rider app / driver app
   | trip_requested, driver_location events
   v
Pub/Sub topic: ride-events
   v
Dataflow streaming job
   + drop malformed events
   + map GPS to district
   + count requests and free drivers per district, 1-minute windows
   v
BigQuery table: demand_by_district (updated every minute)
   v
Looker
   + LookML model: "open requests", "available drivers", "demand ratio"
   + dashboard per city, auto refresh
   + alert: demand ratio > 2.0 for 5 minutes -> notify city ops
```

### What changed for the business

Surge pricing now reads one-minute-old data instead of yesterday's. City managers open their own Looker dashboard and filter by district and hour. The data team's backlog drops because people answer their own questions on shared definitions.

### Where Spark fits

The company also has an old Spark job that scores driver ratings each week. Rewriting it is not a priority, so it moves to Managed Service for Apache Spark as is, reading and writing BigQuery tables. Open source compatibility protects the investment.

## Common pitfalls

+ **Treating BI as only charts.** Looker's value is governed, shared metrics and workflow integration, not only visuals.
- **Using batch where minutes matter.** If the decision expires quickly, use streaming.
- **Confusing Pub/Sub with processing.** Pub/Sub moves messages; Dataflow transforms them.
- **Rewriting working Spark jobs without a reason.** Managed Service for Apache Spark runs them as they are.
- **Copying data into many extracts.** Querying BigQuery directly avoids stale, conflicting copies.

## Exam focus

+ Explain how Looker democratizes data through a shared semantic model.
- Describe the value of Looker on BigQuery: real-time dashboards, self-service and workflow integration.
- Explain why streaming analytics matters for time-sensitive decisions.
- Match Pub/Sub, Dataflow and Managed Service for Apache Spark to their pipeline roles.

## Summary

+ Looker gives everyone governed access to data through LookML models.
- Looker on BigQuery delivers fresh dashboards, alerts and embedded insights.
- Streaming processes events as they happen; batch processes later.
- Pub/Sub ingests events, Dataflow processes them, BigQuery stores and analyzes.
- Managed Service for Apache Spark runs existing Spark and Hadoop workloads.
