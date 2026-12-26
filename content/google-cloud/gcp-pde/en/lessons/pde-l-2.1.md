---
id: pde-l-2.1
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-2.1]
lang: en
title: "Planning data pipelines: batch, streaming and hybrid choices"
summary: "The latency budget decides batch, streaming, or hybrid. Peak burst shape, not daily average, sizes the pipeline. Push triggers beat polling on latency and coupling. Streaming costs continuously, batch costs per run. Most real estates run a deliberate hybrid of the three."
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "Pub/Sub overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Pub/Sub"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Cloud Dataflow overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Dataflow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A media company has three feeds with different tempers. Viewing records arrive continuously and the product team wants counters minutes behind live, royalty reports run monthly from files that land on the first day, and a partner sends a feed every fifteen minutes with a hard requirement that processing never holds more than a few minutes of backlog. The lead data engineer must assign each feed a processing style, defend the choices with latency and cost numbers, and draw the trigger pattern for each flow before a single job is built.
:::

## What you need to know

### Latency requirements choose the style

Pipeline planning starts from the decision the data feeds. A royalty report consumed monthly tolerates a batch job that reads files once, transforms in bulk, and publishes a closed period. A live counter that watches a broadcast spike needs streaming, where records are processed as they arrive and results update continuously. Most estates are hybrid: stream the operational heartbeat, batch the heavy historical joins, and reconcile the two nightly. The exam stem usually signals the style in plain words. Phrases such as within minutes, alert during the event, or current session counts point to streaming. Phrases such as month end close, overnight reconciliation, or large file arrives daily point to batch. Choosing streaming for a monthly report wastes money on always on capacity. Choosing batch for a live alert misses the event it exists to observe. Write the latency budget first, then the style follows with little argument.

### Volume and arrival pattern size the design

Average volume misleads planners. What sizes a pipeline is peak rate, burst shape, and how long the system may lag before results are useless. A feed that averages modest traffic but delivers the whole day in five minutes needs buffering and parallel processing, or a batch window that reads the burst once. Push based ingestion through Pub/Sub absorbs bursts as queued messages, while poll based file watching adds latency equal to the poll interval and can miss the burst rhythm entirely. Planning estimates bytes per day, records per second at peak, and acceptable backlog minutes, then matches those numbers to quotas and worker counts. Exam options that scale workers without mentioning arrival shape often fail during the burst the stem describes. The planning artifact is a small table per feed: source, arrival pattern, latency budget, volume at peak, and chosen style. That table is the answer in waiting when the detailed questions arrive.

### Triggers: push, poll, and schedule

Three trigger families start work. Push triggers react to an event immediately, such as a Pub/Sub message or an object creation notification, which gives low latency and natural decoupling. Poll triggers check a source on an interval, which suits legacy file shares and APIs with no notification support, at the cost of added latency and wasted checks. Schedules start work by clock, which suits period close jobs and hourly snapshots. Hybrid designs combine them: a schedule plus a freshness sensor that waits for the expected file, so the job starts promptly after the file lands instead of at a fixed hour that may precede it. Storage notifications and Pub/Sub are the push backbone in Google Cloud for object and event flows. The exam distinction to keep sharp is latency plus coupling. Push wins on both when the source supports it. Polling is the fallback for sources that cannot announce themselves.

### Cost shape differs by style

Batch processing pays for compute during the run and can use larger, cheaper shapes with aggressive parallelism, then stops. Streaming pays continuously for workers that must stay warm enough to meet latency, including quiet periods at 03:00. Event driven serverless pieces pay per invocation and suit sporadic small tasks. A planning decision therefore weighs the latency budget against the cost of always on capacity. The hybrid pattern appears often: stream just the fields needed for live decisions, and batch transform the full history nightly where bulk economics win. Exam stems mention budget pressure alongside latency needs for this reason. The option that streams everything because streaming sounds modern fails the cost sentence. The option that batches everything fails the latency sentence. Match spend to the moments when freshness actually changes a decision.

### Backlog economics and consumer lag

Planning styles by latency alone misses backlog behaviour, which decides whether a streaming promise survives bad days. A pipeline that processes at exactly average peak rate accumulates lag during every burst and never drains, so capacity planning includes headroom above measured peaks and a stated maximum backlog age. Consumers feel lag as staleness, which the dashboard should display as data age rather than hiding behind current timestamps. Batch windows have the mirror problem: a job sized for average file volume misses its window entirely during month end surges. Exam stems therefore give burst multipliers and acceptable backlog minutes alongside average rates. The design answer sizes for peak plus drain time, buffers bursts in queues or landing zones, and alerts when backlog age breaches the promise. Cost enters because headroom sized for the worst hour of the month idles the rest of the time, which hybrid patterns solve by streaming the urgent slice and batching the bulk. State the backlog budget with the same care as the latency budget.

## How it works in practice

The planning table for the media feeds assigns streaming to live counters through a Pub/Sub topic, batch to royalty files landed in Cloud Storage, and a scheduled hybrid to the partner feed. The gcloud call below creates the live events topic that decouples producers from the streaming job.

```bash
gcloud pubsub topics create viewing-events \
  --project=data-prod-01
gcloud pubsub subscriptions create viewing-counters-sub \
  --topic=viewing-events \
  --project=data-prod-01 \
  --ack-deadline=60
```

Producers publish viewing records without knowing which processors exist, so a new counter service can subscribe later without rewiring the source. The royalty batch reads its monthly files from a landing bucket on a schedule, and the partner flow polls through an orchestrator sensor so each fifteen minute file starts its transform as soon as it lands. Latency, burst shape, and cost each shaped one feed differently, which is the planning outcome the lead engineer wanted.

Sizing the media counters from burst data, the engineer finds marathon peaks at eight times normal rate for ninety minutes. Streaming capacity scales to the peak with a backlog alarm at ten minutes of age, while royalty batch jobs receive a month end surge window extension agreed with finance. The dashboard publishes data age beside the counts, so a slow drain during the marathon reads as operational honesty rather than mysterious freezing. Post event review confirms lag stayed inside budget and trims the peak headroom that proved oversized.

### Comparison

| Feed requirement | Style chosen | Trigger pattern |
| --- | --- | --- |
| Counters minutes behind live | Streaming | Push through Pub/Sub topic |
| Monthly royalty close | Batch | Schedule plus file freshness check |
| Partner file every 15 minutes | Hybrid micro batch | Poll or sensor, then short transform |
| Sporadic small webhooks | Event driven tasks | Push invocation per event |

If a stem gives a latency budget and a cost complaint together, look for the hybrid row rather than an extreme in either direction.

:::predict A warehouse feed arrives as a 30-minute file every hour. Operations needs results within 10 minutes of each arrival, but the source cannot publish events. The nightly history join may take two hours. Which pipeline shape meets both needs?
Use a scheduled or file-arrival-sensitive micro-batch for each hourly file, sized to finish inside the 10-minute freshness budget, and keep the expensive history join in a separate nightly batch. Streaming does not solve a source that cannot emit events and would add continuous cost. Measure peak file size and backlog before promising the service level.
:::

:::warning Common pitfalls
- Streaming a monthly close because real time sounds more advanced.
- Batching a live alert feed and missing the event it exists to catch.
- Polling a source that supports push notifications, adding needless latency.
- Sizing workers from daily averages instead of burst peaks.
- Paying for always on streaming capacity during long quiet periods.
:::

:::exam-lens Exam focus
- Derive batch, streaming, or hybrid from the latency budget in the stem.
- Size for peak arrival shape and acceptable backlog, not averages.
- Prefer push triggers where the source supports them, poll as fallback.
- Weigh always on streaming cost against the value of freshness.
:::

## Summary

- The latency budget decides batch, streaming, or hybrid.
- Peak burst shape, not daily average, sizes the pipeline.
- Push triggers beat polling on latency and coupling.
- Streaming costs continuously, batch costs per run.
- Most real estates run a deliberate hybrid of the three.
