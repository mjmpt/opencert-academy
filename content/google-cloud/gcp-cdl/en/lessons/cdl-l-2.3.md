---
id: cdl-l-2.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.3]
lang: en
title: "Smart analytics and streaming: Looker, BigQuery, Pub/Sub, Dataflow and Managed Service for Apache Spark"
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

:::brief Surge pricing lag and a three-week BI backlog
A ride-sharing operator faces mounting Friday-night complaints: drivers chase surge zones that disappeared hours earlier because demand dashboards rebuild only once overnight from yesterday's batch export. Meanwhile, regional city managers flood the central data team with ad-hoc spreadsheet requests, creating a three-week backlog. The Head of Operations escalates both problems together: "Deliver live demand intelligence inside minutes, and let business managers answer their own questions without breaking metric consistency."
:::

## Looker and governed self-service analytics

**Looker** is Google Cloud's modern business intelligence (BI) and data platform. Its differentiating foundation is a centralized **semantic layer** defined in **LookML**. Data engineers declare canonical business definitions once (for example, exact formulas for "active rider," "completed trip," or "net revenue"), and Looker generates consistent SQL dynamically against live data.

This **democratizes data** safely: non-technical managers explore slices, filter cities, and schedule alerts without writing SQL or emailing analysts, yet every team sees identical numbers because every chart references the same governed LookML model. Paired directly with **BigQuery**, Looker queries fresh warehouse tables in place instead of scattering stale CSV extracts across laptops, enabling three business capabilities:

- **Real-time dashboards**: executive and operational visibility tracking live metrics as events arrive.
- **Governed self-service exploration**: supporting business units while preserving one single source of truth.
- **Workflow integration**: automated threshold alerts (Slack/email/webhook), scheduled PDF briefings, and embedded analytics inside customer-facing portals.

## Real-time streaming versus batch pipelines

**Batch processing** accumulates transactions and transforms them periodically (hourly or nightly), ideal for monthly accounting closes, payroll summaries, and large scheduled ML retraining jobs. **Streaming analytics** processes events continuously the instant they happen, critical whenever insight loses business value rapidly:

- Dynamic pricing and supply/demand balancing in ride-sharing or e-commerce.
- Real-time card fraud blocking before settlement completes.
- Predictive maintenance tracking industrial sensors and fleet telemetry.
- In-session app personalization while shoppers browse active carts.

The guiding architecture question stays concise: **how fast does the value of this answer expire?** If minutes matter, stream it; if tomorrow works, batch often lowers operational cost.

| Pipeline product | Core responsibility | When to select it |
|---|---|---|
| **Pub/Sub** | Asynchronous, scalable event ingestion and messaging | Decoupling many producers from downstream consumers |
| **Dataflow** | Fully managed, autoscaling **Apache Beam** stream and batch processing | Unified streaming + batch transforms with zero cluster ops |
| **Managed Service for Apache Spark** | Managed Apache Spark and Hadoop ecosystem (formerly Dataproc) | Migrating existing Spark code or preserving Spark skills |
| **BigQuery** | Serverless enterprise data warehouse | Storing and querying massive fresh datasets with SQL |
| **Looker** | Governed BI semantic layer, dashboards, alerts | Self-service reporting with consistent shared definitions |

```oca-walkthrough
{
  "id": "cdl-2-3-streaming-pipeline-flow",
  "mode": "flow",
  "title": "Real-time ride-sharing analytics pipeline",
  "caption": "Trace live trip events moving from mobile apps through asynchronous ingestion, streaming transformation, serverless warehousing, and governed BI.",
  "trademark": "Illustrative Google Cloud smart analytics pipeline. Google Cloud, Pub/Sub, Dataflow, BigQuery, and Looker are trademarks of Google LLC. OpenCert Academy is not affiliated with Google.",
  "nodes": [
    { "id": "pubsub", "label": "Pub/Sub (Ingest)" },
    { "id": "dataflow", "label": "Dataflow (Transform)" },
    { "id": "bq", "label": "BigQuery (Analyze)" },
    { "id": "looker", "label": "Looker (Activate BI)" }
  ],
  "steps": [
    {
      "label": "1. Asynchronous event capture",
      "note": "Rider and driver apps publish trip_requested and GPS events to a Pub/Sub topic. Apps never stall waiting for downstream analytics.",
      "activeNodes": ["pubsub"],
      "badge": "Decoupled"
    },
    {
      "label": "2. Windowed stream processing",
      "note": "Dataflow (Apache Beam) filters malformed events, maps coordinates to districts, and aggregates 1-minute supply/demand windows automatically.",
      "activeNodes": ["pubsub", "dataflow"],
      "activeEdge": "pubsub->dataflow",
      "badge": "Autoscaling"
    },
    {
      "label": "3. Continuous warehouse load",
      "note": "Clean 1-minute district aggregates stream straight into BigQuery tables ready for immediate SQL querying alongside historical trip data.",
      "activeNodes": ["dataflow", "bq"],
      "activeEdge": "dataflow->bq",
      "badge": "Fresh data"
    },
    {
      "label": "4. Self-service BI and alerts",
      "note": "Looker queries BigQuery directly using LookML metrics. City ops dashboards refresh live and alert whenever demand ratios exceed 2.0.",
      "activeNodes": ["bq", "looker"],
      "activeEdge": "bq->looker",
      "badge": "LookML"
    }
  ]
}
```

## Preserving existing Spark investments alongside streaming

Not every analytics job requires rewriting onto Apache Beam. When the ride-sharing company also inherits a mature weekly Apache Spark job calculating driver ratings, migrating it directly onto **Managed Service for Apache Spark** keeps existing team skills and open-source libraries intact while offloading cluster provisioning, scaling, and maintenance overhead to Google Cloud.

## Who operates each layer inside a modern analytics team

Clear ownership keeps streaming platforms productive long after launch: **data engineers** maintain Pub/Sub topics, Dataflow jobs, and Spark workloads; **analytics engineers** author and version-control LookML definitions inside Git; **business analysts and city managers** explore governed dashboards and trigger operational alerts; and **executives** review the identical curated KPIs during weekly planning meetings.

## Why open Apache Beam and SQL protect long-term agility

Choosing **Dataflow** built on open-source **Apache Beam** brings a major portability bonus: teams learn one unified programming model handling **both batch and streaming** logic with the same code, eliminating duplicate pipelines that silently disagree on rounding or time-zone rules. Automated **windowing** groups arriving events cleanly into one-minute, five-minute, or hourly buckets even when mobile riders temporarily drop cellular signal and send delayed events minutes later (**late-arriving data**).

Similarly, querying **BigQuery** directly from **Looker** eliminates stale desktop extracts scattered across shared drives and email attachments. When marketing, finance, and operations all inspect one live **LookML semantic layer**, debates shift away from "whose spreadsheet is right?" toward "how do we improve Friday-night driver coverage?"

## Monitoring cost and freshness inside smart analytics

Real-time pipelines run continuously twenty-four hours a day, making cost governance essential. Configure **Cloud Monitoring** alerts tracking Pub/Sub backlog age, Dataflow worker autoscaling caps, and BigQuery slot/bytes usage so a sudden upstream retry storm never inflates monthly bills silently. Right-size pipeline freshness to actual business need: sub-second latency justifies continuous streaming for fraud blocking, while hourly micro-batches deliver nearly identical insight for executive KPI scorecards at far lower operating spend.

Finally, document **data contracts** between application producers and analytics consumers (agreeing on JSON field names, data types, and null handling before shipping app releases) so mobile updates never silently break downstream Dataflow parsers or Looker dashboards during peak traffic.

## Connecting streaming insights straight to operational workflows

Real business value arrives when dashboards stop waiting for manual refresh clicks. With **Looker** wired directly to live **BigQuery** tables, operations managers embed alerts straight into incident chat channels, trigger automated pricing adjustments via webhooks, and distribute scheduled mobile-friendly scorecards to regional directors every Monday morning. Pairing **Pub/Sub** dead-letter topics with **Dataflow** retry policies also ensures malformed payloads never crash live pipelines silently; bad messages route safely into an inspection queue while healthy customer trip events keep flowing cleanly without interruption.

## Keeping governance and latency balanced as teams scale

As more business units consume **Looker** dashboards and streaming datasets, assign clear **pipeline SLAs** documenting expected freshness (for example, "1-minute lag for live surge metrics, 24-hour refresh for monthly finance summaries"), schema-change notification windows, and escalation contacts. Documenting ownership and testing recovery paths quarterly keeps **smart analytics** trustworthy even during peak holiday traffic spikes and unexpected upstream mobile client releases, giving business managers reliable live answers without rebuilding spreadsheets every Friday. Track pipeline latency, error counts, and query cost together monthly so teams keep live analytics fast and economical.

:::predict A product lead asks whether to store raw driver location pings in BigQuery only or route them through Pub/Sub and Dataflow first. Why is Pub/Sub plus Dataflow the better pattern?
**Pub/Sub decouples producers from analytics spikes** so mobile apps never drop requests during sudden concert surges, and **Dataflow** validates, enriches, and aggregates events in flight before writing clean 1-minute summaries into **BigQuery**.
:::

:::warning Avoid creating duplicate spreadsheet extracts or confusing Pub/Sub with processing
**Pub/Sub** moves and buffers messages reliably; it does **not** join, window, or clean schemas (that is **Dataflow's** role). Likewise, exporting BigQuery tables into dozens of separate desktop extracts re-introduces conflicting KPI numbers across departments.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-2.3
Explain how **Looker** and **LookML** democratize governed data without metric drift. Contrast **batch vs. streaming**, and match **Pub/Sub** (messaging/ingestion), **Dataflow** (Apache Beam streaming/batch processing), **Managed Service for Apache Spark** (existing Spark/Hadoop workloads), **BigQuery** (warehouse), and **Looker** (BI) to their exact pipeline roles.
:::
