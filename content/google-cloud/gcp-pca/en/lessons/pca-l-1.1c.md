---
id: pca-l-1.1c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.1]
lang: en
title: "Integration, data movement and observability as design requirements"
summary: "How to design integrations with external systems (APIs, events, files), plan data movement and egress, and build observability into the architecture from the start."
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "What is Pub/Sub? (Google Cloud)"
    checked: 2026-11-24
    expect: ["pub/sub"]
  - url: https://cloud.google.com/apigee/docs/api-platform/get-started/what-apigee
    title: "What is Apigee? (Google Cloud)"
    checked: 2026-11-24
    expect: ["apigee"]
  - url: https://cloud.google.com/stackdriver/docs
    title: "Google Cloud Observability documentation"
    checked: 2026-11-24
    expect: ["observability"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud)"
    checked: 2026-11-24
    expect: ["dataflow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-vendor telemetry pipeline requires decoupling and observability
An insurance company is building a claims platform on Google Cloud. It must exchange data with 40 repair shops (some with modern APIs, some that only upload CSV files at night), a fraud scoring vendor that answers in under a second, the company's mainframe policy system on-premises, and a data warehouse for regulators. The first design draft shows boxes for the core services but nothing about how data enters and leaves, or how anyone will know when an integration breaks. The review board sends it back with one comment: "Integration and observability are requirements, not details."
:::

## Design integration, data movement, and observability upfront

### Integration patterns

| Pattern | When to use | Google Cloud options |
|---|---|---|
| Synchronous API | Caller needs an answer now (fraud score, price) | Cloud Run or GKE services behind a load balancer; Apigee for managed APIs |
| Asynchronous messaging | Producer and consumer work at different speeds; fan-out to many consumers | Pub/Sub topics and subscriptions |
| Event-driven | React to something that happened (file uploaded, record changed) | Eventarc, Pub/Sub, Cloud Storage notifications |
| Batch file transfer | Partners send files on a schedule | Cloud Storage buckets, Storage Transfer Service, scheduled processing |
| Data streaming and transformation | Continuous data with transformations | Pub/Sub plus Dataflow |
| Change data capture | Replicate database changes to other systems | Datastream into BigQuery or Cloud Storage |

Choose the pattern from the interaction, not from habit. A claim submission can be accepted synchronously ("received") while assessment runs asynchronously behind a Pub/Sub topic.

### Managing APIs

When many partners call your APIs, an API management layer such as **Apigee** gives you API keys or OAuth, quotas and rate limits, analytics, a developer portal, versioning and policy enforcement in one place. Internally, services can call each other directly or through a service mesh. Externally exposed APIs should never be the raw backend endpoints.

### Data movement

Every dataset in the design needs answers to: where it is created, where it is stored, where it is copied, how often, how large, and who may see it.

- **Egress costs**: data leaving Google Cloud, or moving between regions, is charged. Placing compute near data reduces cost and latency.
- **Latency**: cross-region and on-premises round trips add milliseconds that matter for synchronous calls.
- **Security**: data in transit uses TLS; private connectivity (Cloud Interconnect, HA VPN, Private Service Connect) keeps traffic off the public internet.
- **Format and contracts**: agree on schemas (for example with Pub/Sub schemas) so producers and consumers stay compatible.

### Observability by design

Google Cloud Observability (Cloud Monitoring, Cloud Logging, Cloud Trace, Cloud Profiler and Error Reporting) collects metrics, logs and traces. Designing for it means:

- Every service writes **structured logs** with a correlation ID that follows a request across services.
- Services export **metrics** that match the business: claims submitted, partner calls failing, queue age.
- **Distributed tracing** shows where time goes in a request that crosses several services.
- **Service level objectives (SLOs)** for critical journeys, with alerts on burn rate.
- Dashboards for each integration so operations can see a partner's failures quickly.

### Choosing between Pub/Sub, Eventarc and direct calls

Three questions decide the integration mechanism. Does the caller need the result to continue? Then a synchronous API call with a timeout and a fallback. Does one event need to reach several independent consumers, or does the consumer need to work at its own pace? Then Pub/Sub, with a subscription per consumer, retries and a dead-letter topic. Is the trigger a change in a Google Cloud service, such as a new object in a bucket or an audit log entry? Then Eventarc routes the event to Cloud Run or workflows with filtering, without custom polling code. Writing these three questions into the design template keeps teams from defaulting to synchronous REST calls between every pair of services.

## Eliminate brittle point-to-point scripts across teams

The revised integration section of the claims design:

1. **Repair shops with APIs** call `POST /claims/{id}/estimates` on Apigee, which validates OAuth tokens, applies a quota per shop and forwards to a Cloud Run service.
2. **Repair shops with files** upload CSVs to a dedicated Cloud Storage bucket per shop (signed URLs or a transfer tool). An object finalize event triggers a Cloud Run job that validates and loads the file, and rejects bad rows into an error bucket with a notification to the shop.
3. **Fraud vendor**: synchronous call from the claims service with a 800 ms timeout and a fallback ("score pending") when the vendor is slow, so claim intake does not stop.
4. **Mainframe**: claims events are published to Pub/Sub; an integration service on-premises consumes them over Cloud Interconnect and updates policy records; policy changes come back through Datastream or a nightly extract.
5. **Regulator warehouse**: Dataflow streams claim events into BigQuery tables partitioned by date, with authorized views for regulators.

Observability for the integrations:

```yaml
# Example SLO definition idea for the estimates API (Cloud Monitoring)
service: claims-estimates-api
slo:
  goal: 0.995          # 99.5 % of requests succeed
  rolling_period: 28d
  sli: request-based, good = HTTP 2xx and 4xx (client errors), bad = 5xx
alerting:
  burn_rate: fast 14x over 1h, slow 2x over 24h
```

Each partner has a log-based metric for failed submissions and a dashboard tile. When shop 17's uploads fail at 02:00, the on-call engineer sees it before the shop calls.

Define correlation IDs, structured JSON logging, and alerting ownership before writing service code so platform teams can debug cross-service latency from day one in production.

:::predict Why is Pub/Sub preferred over direct synchronous HTTP calls between microservices handling spiky event loads?
Pub/Sub buffers bursts asynchronously so downstream consumers scale smoothly without dropping events or cascading timeouts.
:::

:::warning Avoid treating logging and monitoring as post-launch add-ons
- **Synchronous calls for everything.** One slow dependency stalls the whole flow. Use asynchronous messaging where users do not need an immediate answer.
- **Exposing backends directly to partners.** No quotas, no analytics, no versioning. Put an API management layer in front.
- **Ignoring egress.** Moving large datasets across regions or back on-premises adds cost every month.
- **No schema agreements.** A partner changes a field and consumers break silently. Version and validate schemas.
- **Observability added after launch.** Problems then take days to diagnose. Design logs, metrics, traces and SLOs from day one.
- **No dead-letter handling.** Messages that cannot be processed disappear or block the queue. Use dead-letter topics and alerts.
:::

:::exam-lens Embed SLOs, tracing, and decoupled integration into initial designs
- Choose synchronous, asynchronous, event-driven, batch or streaming integration for a scenario.
- Recommend Apigee for managing partner and public APIs.
- Plan data movement with egress, latency and security in mind.
- Include observability (logs, metrics, traces, SLOs, alerts) as a design requirement.

Key takeaways:

- Integrations follow the interaction: APIs for answers, Pub/Sub for decoupling, events for reactions, batch for files.
- Apigee manages external APIs with security, quotas and analytics.
- Every dataset has a planned path, with cost, latency and security considered.
- Observability is designed in: structured logs, business metrics, traces and SLOs.
- Integration failures need visible dashboards and dead-letter handling.
:::
