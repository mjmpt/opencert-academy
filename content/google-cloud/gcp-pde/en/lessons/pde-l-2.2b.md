---
id: pde-l-2.2b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-2.2]
lang: en
title: "Building streaming pipelines: windowing, watermarks and triggers"
summary: "Event time makes results a function of the data, not machine delay. Window type encodes the business definition of the aggregate. Watermarks plus allowed lateness tune promptness against completeness. Triggers decide pane timing, accumulation decides pane meaning. Late handling beyond the bound must be explicit, not accidental."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/dataflow/docs/concepts/streaming-pipelines
    title: "Streaming pipelines in Dataflow (Google Cloud)"
    checked: 2026-12-10
    expect: ["streaming"]
  - url: https://docs.cloud.google.com/dataflow/model/programming-model
    title: "Dataflow programming model (Google Cloud)"
    checked: 2026-12-10
    expect: ["programming model"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A streaming service counts concurrent viewers per programme every minute for a live operations dashboard. Events arrive from phones with clock skew, some arrive minutes late after tunnels, and a weekend marathon triples volume. The first prototype grouped by arrival minute and produced counts that jumped whenever late events landed. The engineer must rebuild the aggregations around event time, with windows, watermarks, and triggers chosen to match how late the business accepts corrections.
:::

## What you need to know

### Event time, not processing time

Streaming pipelines carry two clocks. Event time is when the viewing happened, taken from the event timestamp. Processing time is when the server handled the record. Grouping by processing time makes results depend on machine delays, retries, and backlog, so the same input produces different counts on a busy day. Grouping by event time makes results a function of the data, which is the fidelity property dashboards need. Phone clock skew and tunnel delays mean event timestamps arrive out of order, which the Beam model handles through windowing and watermarks rather than pretending order exists. The exam vocabulary is direct: event time correctness under late and out of order data. Options that bucket by arrival time fail that test whenever the stem mentions skew, delay, or backlog. Choose event time windows for metrics that describe when things happened, and reserve processing time for operational measures such as queue age.

### Windows slice the stream

A window assigns each element to a time slice for aggregation. Fixed windows such as one minute tumbling buckets suit per minute counts. Sliding windows such as a five minute window advancing every minute suit rolling averages. Session windows group activity separated by a gap, which suits watching sessions with inactivity gaps. Beam assigns elements to windows by timestamp, and aggregations compute per window. The choice is a business definition disguised as a setting: a one minute fixed count answers a different question from a five minute rolling count. Marathon volume does not change the window logic, only the parallelism behind it. Exam stems give the business question first, for example five minute rolling concurrency. Translate that sentence into the window type before discussing any other setting. Tumbling windows on a rolling question produce spiky charts and wrong answers with correct code.

### Watermarks estimate completeness

A watermark is the runner estimate of event time progress: the point before which data is assumed complete. When the watermark passes the end of a window, the runner considers that window ready to emit. Watermarks advance as sources report progress and as the runner tracks maximum seen timestamps minus allowed lateness. Setting allowed lateness too small emits early results that late events then correct or miss entirely. Setting it too large delays every result, which can break a live dashboard promise. The marathon and tunnel cases set the practical bound: measure p99 lateness from real events, choose allowed lateness just beyond it, and accept that rarer stragglers fall into the late handling rule. Exam options that promise exact results with zero lateness on skewed phone clocks are mathematically unavailable. The watermark converts an accuracy and latency trade into an explicit, tunable number.

### Triggers and accumulation decide emissions

Triggers decide when a window emits pane results: after the watermark passes the end, repeatedly as late data arrives, or on additional conditions such as element count. Accumulation mode decides whether later panes replace or append to earlier ones. A live dashboard usually wants early panes replaced by corrected panes, which is accumulating mode with a trigger that fires at watermark and again for late data within the allowed window. Financial corrections downstream may want appending panes with retractions handled by the consumer. Data arriving after allowed lateness ends up dropped or routed to a late data side output, and that rule must be explicit in the design. The exam pattern names the trade in business words: show provisional counts now and correct them as late data lands. That sentence describes early and late firings with accumulation. Count every clause in the stem and map each to a trigger property.

### State, late data side outputs, and dashboard contracts

Streaming correctness extends beyond windows into state management and consumer contracts. Aggregations over long sessions hold state that must be sized and expired deliberately, or memory growth slows the job during marathon events. Beam state and timers need cleanup rules aligned with window lifetimes, especially for session windows that can extend indefinitely for always on viewers. Data arriving beyond allowed lateness deserves a side output with alerting, because silently dropped stragglers bias prime time metrics exactly when accuracy matters most. Dashboard contracts state pane semantics in business language: provisional values update as late data lands, final values close after the allowed lateness horizon. Consumers who treat provisional panes as final misread the system, so labelling belongs in the design. Exam stems combining skew, volume, and dashboard trust are testing all four properties together. Event time, watermarks, triggers, and explicit late handling form one contract, not four independent settings to tune in isolation.

## How it works in practice

The rebuilt counter uses a five minute sliding window advancing every minute, allowed lateness of ten minutes based on measured phone delay, and a trigger that emits at the watermark and again for late panes. The Python sketch below groups parsed viewers into event time windows and counts per programme.

```python
import apache_beam as beam
from apache_beam.transforms.trigger import AccumulationMode, AfterCount, AfterWatermark, Repeatedly
from apache_beam.transforms.window import SlidingWindows

with beam.Pipeline() as pipeline:
    parsed = pipeline | "ReadViewers" >> beam.io.ReadFromPubSub(
        topic="projects/data-prod-01/topics/viewing-events"
    )
    windowed = (
        parsed
        | "SlidingFiveMinutes" >> beam.WindowInto(
            SlidingWindows(size=300, period=60),
            trigger=Repeatedly(AfterWatermark(late=AfterCount(1))),
            accumulation_mode=AccumulationMode.ACCUMULATING,
        )
        | "CountPerProgramme" >> beam.combiners.CountPerKey()
    )
```

Late tunnel events now land inside their original five minute window, the count pane updates instead of double counting, and the dashboard shows a provisional value at the watermark followed by a corrected value when stragglers arrive. Clock skew shifts individual events slightly, yet the aggregate definition stays stable because event time bucketing does not depend on arrival order. Volume spikes scale workers through Dataflow autoscaling instead of changing the business logic. The prototype bug was a clock choice, and the fix reads as a clock choice.

Instrumenting the rebuilt counter, the team routes beyond lateness events to a late side output dataset with a daily volume report. Session state limits prevent marathon viewers from holding windows open forever, and the dashboard legend now reads provisional until the watermark plus lateness horizon passes. A tunnel delay incident produces visible late volume and corrected panes instead of silent undercounts. Product accepts the provisional labelling because the contract now states exactly when numbers become final.

### Comparison

| Concept | Question it answers | Wrong setting symptom |
| --- | --- | --- |
| Event time | When did it happen? | Counts jump with backlog and retries |
| Window type | Which slice aggregates it? | Rolling question answered with spiky buckets |
| Watermark plus lateness | When is a window complete enough? | Early wrong panes or useless delay |
| Trigger | When does a pane emit? | Corrections never reach the dashboard |

Translate each business clause into one of these four rows. A missing row means a missing setting in the design.

:::warning Common pitfalls
- Bucketing by processing time for metrics about when events happened.
- Using tumbling windows for a rolling average question.
- Setting allowed lateness to zero on skewed device clocks.
- Emitting late panes in appending mode to a dashboard that expects replacement.
- Dropping very late data with no side output or alert.
:::

:::exam-lens Exam focus
- Bucket by event time when correctness under lateness matters.
- Translate rolling, tumbling, and session wording into window types.
- Size allowed lateness from measured delay, beyond p99 if needed.
- Match trigger firings and accumulation mode to provisional then corrected panes.
:::

:::predict A daily invoice feed has 3 percent malformed rows after a supplier added an optional field; the accepted rows reconcile, but the job reports row errors. Should operations rerun the whole feed unchanged or isolate rejects and validate the schema change?
Keep the immutable input, route malformed records to a dated reject set, review the new field against the contract, then replay the corrected partition idempotently. Repeating unchanged input would reproduce the same errors and risks duplicate effects.
:::

## Summary

- Event time makes results a function of the data, not machine delay.
- Window type encodes the business definition of the aggregate.
- Watermarks plus allowed lateness tune promptness against completeness.
- Triggers decide pane timing, accumulation decides pane meaning.
- Late handling beyond the bound must be explicit, not accidental.
