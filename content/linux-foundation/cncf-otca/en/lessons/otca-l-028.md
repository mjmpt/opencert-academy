---
id: otca-l-028
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-4.4
lang: en
title: Manage telemetry schema changes across producers and consumers
summary: Use schema URLs and staged compatibility checks to manage semantic convention changes without breaking
  dashboards and alerts.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/schemas/
  title: Telemetry Schemas
  checked: '2026-12-13'
  expect:
  - Telemetry schemas are identified by Schema URLs
  - telemetry consumers may transform the telemetry data
- url: https://opentelemetry.io/docs/specs/semconv/non-normative/http-migration/
  title: HTTP semantic convention stability migration
  checked: '2026-12-13'
  expect:
  - implement a migration plan
- url: https://opentelemetry.io/docs/concepts/semantic-conventions/
  title: Semantic Conventions
  checked: '2026-12-13'
  expect:
  - specify common names for different kinds of operations and data
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A software company upgrades its HTTP instrumentation across several services. The new release emits updated semantic convention attributes, while dashboards, alerts, and data lake jobs still query the previous names. The observability lead needs to identify the schema in each stream, preserve useful queries during rollout, and avoid silently combining incompatible fields.

## What you need to know

### A schema describes a versioned change path

OpenTelemetry semantic conventions give commonly understood names and meanings to attributes and operations. A convention lets instrumentation and telemetry consumers use the same vocabulary for concepts such as a service, URL, or server address. The conventions evolve. A field may be renamed, its meaning may be clarified, or a more stable convention may replace an experimental one. A schema describes transformations needed to move telemetry between schema versions when such a transformation is possible.

A schema URL identifies a particular schema version. Telemetry producers can attach that URL so downstream consumers know which convention version shaped the data. OTLP carries schema URL fields for resource and instrumentation scope data. The specification defines precedence when both resource and instrumentation scope schema URLs are present: the more specific instrumentation scope value takes precedence for the contained instrumentation data. Consumers can use schema information to transform data toward the version expected by a dashboard or other point of use.

Schema metadata is not a complete description of every value in a record. The OpenTelemetry schema mechanism is focused on transformations associated with semantic convention evolution. It does not declare every valid attribute value or every metric type. A schema URL is therefore useful compatibility context, not a substitute for inspecting the actual telemetry and consumer assumptions.

### Compatibility is a producer and consumer problem

Changing instrumentation affects producers. Queries, dashboards, alerts, and storage jobs are consumers. A migration is safe only when the producer’s emitted data and consumers’ expected fields remain compatible across the rollout. A producer upgrade may emit a new attribute while old services still emit the previous one. Some transitions can be represented with a schema transformation. Others cannot be mapped without loss or ambiguity. For example, if the new convention changes the meaning or units of a field, merely copying its value under a new name can mislead analysis.

OpenTelemetry publishes schemas for its semantic conventions at a well-known path and ties the schema version to the semantic-conventions version. Instrumentation can associate emitted telemetry with the applicable schema URL. A consumer that understands the schema may transform data to its expected version. Support varies across implementations and backends, so an administrator must verify the actual path end to end. Do not assume that a collector, storage backend, or dashboard automatically fetches and applies every schema.

### Stage the migration

First inventory producers and consumers. Record which instrumentation versions are deployed, which attributes each emits, and which dashboards, alerts, processors, and queries read those attributes. Include archived data and long retention windows if historical comparison matters. Then read the migration guidance for the particular convention change. Determine whether a schema mapping exists, whether it is reversible, and whether both old and new names can temporarily be emitted or queried.

Next test the transformation using representative telemetry from each producer version. Compare resulting fields and values, not just whether a query returns rows. Check dashboard units, cardinality, grouping, and alert thresholds. A renamed attribute can cause an alert to return no series. A changed value domain can keep the alert active but change its meaning. Data pipelines should make the source schema visible and should avoid merging records with different semantics under one label without an explicit conversion.

Deploy in a controlled order. A common approach is to make consumers tolerate both forms first, then roll out producers, observe the mixed period, and finally remove compatibility handling after old producers are gone and retention needs are met. The safe order may differ if a Collector processor performs the transformation centrally. In that case, test its version and configuration against both schema generations. Keep a rollback path that restores known working instrumentation or consumer queries.

### Prefer explicit mapping over guesswork

A schema transformation is a declared mapping, not a general-purpose inference engine. If the schema says a key was renamed, consumers can apply that known change. If an organization changes a custom attribute with no published mapping, define and document the organization’s migration explicitly. Preserve distinctions that matter. Do not map two different old fields into one new field merely to make a chart appear continuous. If data cannot be transformed safely, expose separate series or annotate the discontinuity.

Schema URLs also do not replace version control. Pin instrumentation and Collector versions in deployment records. Keep schema-aware query changes in code review. Note the rollout dates so an incident responder can correlate a sudden change in field names with a deployment. Where supported, retain the original schema URL in the stored data or the pipeline’s diagnostic context. A consumer should be able to explain which transformation it applied.

## How it works in practice

For the HTTP instrumentation rollout, the team selects one staging service that emits the old convention and one that emits the new convention. It captures a small set of requests with their resource and instrumentation scope metadata. The team checks the schema URLs and compares attributes used in the existing latency dashboard and error-rate alert. It then verifies the relevant OpenTelemetry HTTP migration guidance rather than guessing that similarly named fields have identical meaning.

The dashboard query is updated to accept both supported forms during rollout. The team tests old-only, new-only, and mixed datasets. It checks that status grouping and latency units remain consistent, and that absent fields do not produce a false zero. In staging, it upgrades one service, confirms its emitted schema metadata, and observes Collector processing and backend storage. A canary alert compares old and new query results before the change is expanded.

The team records the mapping and rollout window in the repository. When the last old producer is removed, it waits until the agreed retention period no longer requires old-form data. It then removes the temporary query branch in a separate reviewed change. If the migration guide offers no safe transform for a changed meaning, the team starts a new dashboard series and marks the transition rather than fabricating historical equivalence.

Use this sequence for a convention update:

1. Identify the exact producer and consumer versions involved.
2. Read the migration guidance and identify any schema URL or transformation.
3. Inventory fields, meanings, units, cardinality, and queries that depend on them.
4. Test old, new, and mixed telemetry against the actual Collector and backend.
5. Make consumers compatible before or alongside producer rollout.
6. Canary the change and compare both data correctness and alert behavior.
7. Remove compatibility logic only after old producers and required historical data are accounted for.

| Change case | Safe handling | Reason |
|---|---|---|
| Attribute renamed with documented schema mapping | Apply and test the declared transformation | The mapping identifies how consumers can interpret the earlier form |
| Attribute meaning or unit changed | Treat as a semantic change and validate separately | Same-looking values may no longer be comparable |
| Custom attribute renamed without a published schema | Define an explicit local mapping or retain distinct fields | The standard schema cannot infer organization-specific intent |
| Mixed producer versions during rollout | Make consumers handle both forms and tag versions | Prevents missing series while keeping provenance visible |

## Common pitfalls

- **Assuming the field name is the whole schema.** Confirm meaning, type, unit, and status before treating values as equivalent.
- **Believing every backend applies schema transformations automatically.** Verify support and configuration in the deployed components.
- **Changing producers before checking alerts and dashboards.** A query can stop matching without generating a visible application error.
- **Deleting the old form immediately.** Mixed deployments and retained historical data may still depend on it.
- **Combining incompatible values into one series.** Keep separate series when a valid transformation is unavailable.
- **Ignoring schema URL scope.** Check resource and instrumentation scope metadata and apply the documented precedence.

## Exam focus

- Explain what a schema URL communicates about telemetry conventions.
- Describe the roles of producers, consumers, and schema transformations.
- Distinguish a compatible rename from a change that alters meaning.
- Select a staged migration that accounts for mixed versions and downstream queries.
- Recognize that schema metadata does not fully define every telemetry value.

## Summary

- Semantic conventions give producers and consumers a shared vocabulary.
- Schema URLs identify convention versions and can support defined transformations.
- Compatibility must be tested across instrumentation, Collector, backend, and queries.
- Mixed-version rollout requires visible provenance and a planned compatibility period.
- When equivalence is uncertain, preserve separate data and document the transition.
