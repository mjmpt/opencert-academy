---
id: ace-l-2.2c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: en
title: "Pub/Sub and Dataflow: moving and processing data"
summary: "Plan messaging with Pub/Sub topics and subscriptions, and batch or streaming processing with Dataflow and BigQuery."
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "Pub/Sub overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["pub/sub", "subscription"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["dataflow", "apache beam"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
The retailer wants order events to reach three consumers at the same time: the warehouse system, an email service and an analytics pipeline. Order spikes during sales must not lose events, and the analytics team wants the events in BigQuery within a minute. A separate nightly job must clean a large file in Cloud Storage and load it into BigQuery. You design the flow with managed services.
:::

## Pub/Sub messaging and Dataflow pipelines

### Pub/Sub

**Pub/Sub** is a global, managed messaging service. Publishers send **messages** to a **topic**. Each **subscription** attached to the topic receives its own copy of every message, so adding a consumer does not affect the others. Pub/Sub decouples senders from receivers and absorbs bursts.

Subscription types:

| Type | Delivery | Use |
|---|---|---|
| Pull | Subscriber asks for messages | Workers that control their own pace |
| Push | Pub/Sub sends to an HTTPS endpoint | Cloud Run services and functions |
| BigQuery subscription | Writes directly to a table | Streaming into analytics without code |
| Cloud Storage subscription | Writes batches of messages to files | Archiving |

Key behaviors:

- Delivery is **at least once** by default. A message can arrive more than once, so consumers must be idempotent. Exactly-once delivery is available for pull subscriptions as an option.
- A subscriber must **acknowledge** a message within the **ack deadline**, or Pub/Sub redelivers it.
- A **dead-letter topic** collects messages that fail after a set number of attempts, so a poison message does not block the flow.
- Ordering is optional: set an **ordering key** if messages for one key must arrive in order.
- Messages are retained for undelivered subscriptions for a configurable period (default seven days for subscription retention).

### Dataflow

**Dataflow** is a managed service that runs **Apache Beam** pipelines for batch and streaming data. You write a pipeline once and Dataflow provisions workers, autoscales them and handles retries. It reads from sources such as Pub/Sub, Cloud Storage and BigQuery, transforms the data (parse, filter, window, aggregate) and writes to sinks. **Google-provided templates** cover common jobs, for example Pub/Sub to BigQuery or Cloud Storage text to BigQuery, so you can run them without writing code.

### Related processing services

| Service | When to choose |
|---|---|
| Dataflow | Custom or templated stream and batch pipelines, serverless |
| Dataproc | Existing Spark and Hadoop jobs, managed clusters |
| BigQuery SQL and scheduled queries | Transformations that SQL can express |
| Cloud Composer | Orchestrating many tasks with Apache Airflow |
| Cloud Run functions | Light per-message processing |

## Wire an event-driven ingestion flow

Create the topic and three subscriptions, one per consumer. The analytics subscription writes directly to BigQuery:

```bash
gcloud pubsub topics create orders

gcloud pubsub subscriptions create orders-warehouse --topic=orders \
  --ack-deadline=60 --dead-letter-topic=orders-dlq --max-delivery-attempts=5

gcloud pubsub subscriptions create orders-email --topic=orders \
  --push-endpoint=https://email-svc-abc123-ez.a.run.app/events \
  --push-auth-service-account=pubsub-push-sa@ecom-web-dev-4822.iam.gserviceaccount.com

gcloud pubsub subscriptions create orders-analytics --topic=orders \
  --bigquery-table=ecom-data-dev-4823:clickstream.orders --use-topic-schema
```

The dead-letter topic must exist first, and the Pub/Sub service agent needs permission to publish to it and to acknowledge from the source subscription. A BigQuery subscription needs the service agent to have BigQuery Data Editor on the dataset.

Publish a test message and pull it from the warehouse subscription:

```bash
gcloud pubsub topics publish orders --message='{"order_id":"A1001","total":59.90}' --attribute=region=eu
gcloud pubsub subscriptions pull orders-warehouse --auto-ack --limit=1
```

For the nightly file clean-up, use a Google-provided Dataflow template. This example loads text from Cloud Storage into BigQuery using a JavaScript function for cleaning:

```bash
gcloud dataflow jobs run nightly-clean \
  --gcs-location=gs://dataflow-templates-europe-west4/latest/GCS_Text_to_BigQuery \
  --region=europe-west4 \
  --parameters=inputFilePattern=gs://retail-landing/nightly/*.csv,\
JSONPath=gs://retail-landing/schema.json,\
outputTable=ecom-data-dev-4823:clickstream.clean,\
bigQueryLoadingTemporaryDirectory=gs://retail-landing/tmp,\
javascriptTextTransformGcsPath=gs://retail-landing/clean.js,\
javascriptTextTransformFunctionName=transform
```

The job runs as a worker service account. Give that account read access to the bucket and write access to the dataset, and avoid using the default Compute Engine account.

To check streaming health, watch the **oldest unacked message age** metric for each subscription in Cloud Monitoring. If it grows, consumers are slower than publishers.

### Putting it together

```
Order service --publish--> Pub/Sub topic "orders"
                               |-- pull sub --> warehouse workers
                               |-- push sub --> email Cloud Run service
                               |-- BigQuery sub --> clickstream.orders
```

Dead-letter topics and monitoring complete the design. This pattern is event-driven integration, which scales without any change to the order service when a fourth consumer is added.

### Designing the order pipeline end to end

Walk through what happens during a sale. Ten thousand orders arrive in one minute. The order service publishes each event and returns quickly, because publishing is cheap and does not wait for consumers. The warehouse workers pull at their own pace. If they fall behind, messages wait in the subscription backlog, up to the retention period, and nothing is lost. The email service is a push endpoint on Cloud Run, which scales instances to the push rate, and Pub/Sub slows delivery when the endpoint returns errors. The analytics subscription writes rows into BigQuery without any code to maintain.

Now consider failure. A malformed order message makes the warehouse worker crash on every attempt. After five attempts the message moves to the dead-letter topic, where an alert fires and an engineer inspects it later. If the BigQuery table schema changes, the BigQuery subscription starts failing, and messages remain in the subscription until it is fixed or until they expire. Replay is possible: Pub/Sub can **seek** a subscription to a timestamp or snapshot to redeliver messages after a bug fix, as long as the messages are within retention.

Compare this with alternatives. A direct call from the order service to each consumer couples them and fails when any consumer is slow. A Cloud Tasks queue is better when you need to control rate and retry for a single target. Workflows orchestrates a sequence of steps with state. Choose Pub/Sub when many independent consumers need the same event.

Cost and location matter as well. Pub/Sub is billed on the volume of data published and delivered, and messages stay in Google's network, which keeps it regional-aware by default through message storage policies. You can restrict where messages are stored to meet residency rules. Dataflow bills for the worker resources used per second, so streaming jobs that run all day need right-sized workers and autoscaling limits.

## Operational gotchas to watch for

- **Assuming exactly-once by default.** Plan for duplicates with idempotent handlers or message IDs.
- **Not setting a dead-letter topic.** One malformed message can be retried forever.
- **Ack deadline too short.** Messages are redelivered while still being processed. Extend the deadline or acknowledge only when done.
- **Using push to an endpoint that returns errors during a deploy.** Pub/Sub retries with backoff, so make the endpoint resilient.
- **Writing a custom pipeline when a template exists.** Use the templates first.
- **Ignoring subscription backlog.** Alert on oldest unacked message age.

:::warning Pub/Sub guarantees at-least-once delivery
Downstream subscribers can occasionally receive the same Pub/Sub message more than once during retries or worker restarts. Design Cloud Run handlers and **Dataflow** pipelines to be **idempotent** (for example, using a unique event ID or upsert key) so duplicate deliveries never double-charge or double-insert rows.
:::

:::predict A reporting service expects every published event to trigger both a BigQuery archival pipeline and a real-time Slack alert service independently. How should you structure Pub/Sub?
Attach **two separate subscriptions** to the same **Pub/Sub topic** (one for the archival pipeline, one for the alerting handler). Every subscription receives its own independent copy of every message published to that topic.
:::

When troubleshooting stuck ingestion pipelines, check subscription **backlog size** and **oldest unacked message age** in Cloud Monitoring first, and attach a **dead-letter topic** so poison-pill messages that fail repeatedly are captured for inspection instead of looping forever.

:::exam-lens What the exam tests
- Choose Pub/Sub for decoupled, asynchronous, fan-out messaging.
- Choose pull or push by who controls the pace.
- Recognise Dataflow as the managed Beam service for batch and streaming.
- Pick a BigQuery subscription or a Dataflow template to land streams in BigQuery.
- Read backlog and age metrics to diagnose slow consumers.
:::
