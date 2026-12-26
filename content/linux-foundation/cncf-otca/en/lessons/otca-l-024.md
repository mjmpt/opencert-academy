---
id: otca-l-024
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-3.5
lang: en
title: Transform telemetry with explicit safeguards
summary: Apply filtering, attribute changes, and OTTL transformations with controlled scope.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/transforming-telemetry/
  title: Transforming telemetry (OpenTelemetry)
  checked: '2026-12-17'
  expect:
  - convenient place to transform data before sending it to a vendor or other systems
  - matches one of its OTTL conditions
- url: https://opentelemetry.io/docs/collector/configuration/
  title: Collector configuration (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - After each pipeline component is configured you must enable it
  - When referring to nested keys in YAML paths, make sure to use double colons
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A media company is sending application telemetry to two backends during a migration. Security review finds that request records may include a customer token, and the legacy backend should receive only production service data. The observability team must remove the sensitive field and filter the legacy route without hiding useful telemetry from the new platform.
:::

## What you need to know

### Transformations happen in the Collector path

Collector processors can transform, filter, or enrich telemetry before export. This makes the Collector a useful policy point for data quality, governance, cost, and security controls. It does not remove the need to control what applications emit or who can access the backends. A transformation should be tested against representative data and reviewed as executable policy.

The processor must be configured and included in the relevant pipeline. Defining a processor block alone does not activate it. A transformation can be scoped to traces, metrics, or logs, so verify that the sensitive field and intended destination exist in the signal on which the rule operates.

### Choose a processor by intent

The attributes processor can insert, update, replace, or delete attributes on spans and metrics. The resource processor handles resource attributes, which describe the entity producing telemetry, such as a service or host. Choose the resource processor when changing infrastructure identity metadata. Choose the attributes processor when changing attributes on telemetry records. The distinction avoids changing an event-level field when the policy concerns the reporting service, or vice versa.

The filter processor drops telemetry matching its conditions. That action is consequential: a filter is not a redaction rule. If a record is dropped, downstream systems cannot use any of its remaining fields. Conversely, deleting a sensitive attribute can preserve the rest of the record. Select the least destructive operation that meets the requirement.

The transform processor uses OpenTelemetry Transformation Language (OTTL) statements for more advanced changes across signal types. Statements can be conditional, and their configured order matters. Metrics-specific renaming may call for the metrics transform processor. Read the current component documentation and check that the deployed distribution includes the selected processor.

### Understand filter behavior and failure modes

The filter processor removes telemetry that matches a configured condition. A condition written as “service name equals legacy-only service” drops those matching spans. A condition that describes what to keep may need an inverse comparison, depending on the processor configuration. Read the semantics carefully: a logically reversed condition can silently remove the data that operators expected to retain.

Error handling also affects outcomes. A transformation can encounter malformed or unexpected data. The configured error mode governs what the processor does when an expression fails. Do not choose an ignore behavior casually for a security transformation. If a privacy rule fails open, an unredacted record may continue. If a filter rule fails closed, valid data may disappear. Choose behavior based on policy, then alert on failures and test the edge cases.

### Protect useful context

Deleting or replacing attributes may change troubleshooting value and backend queries. Before changing a commonly used key, search dashboards, alert rules, and retention jobs that depend on it. Prefer stable semantic conventions for names and types. When adding metadata, avoid attaching personal or secret values and avoid high-cardinality fields that can inflate storage or indexing costs. Resource detection can enrich records, but it should be limited to attributes needed by operators.

## How it works in practice

Suppose the legacy exporter should receive spans only from `media-api`, and a token attribute must be removed before either exporter sees the spans. The following example illustrates the intent using contrib processors. Confirm the exact components and configuration supported by the deployed distribution before adopting it.

```yaml
processors:
  attributes/remove-token:
    actions:
      - key: customer.token
        action: delete
  filter/legacy-service:
    error_mode: propagate
    traces:
      span:
        - resource.attributes["service.name"] != "media-api"

service:
  pipelines:
    traces/legacy:
      receivers: [otlp]
      processors: [attributes/remove-token, filter/legacy-service, batch]
      exporters: [otlp/legacy]
```

The attribute action removes the token field. The filter condition drops spans whose service name is not `media-api`, so matching `media-api` spans remain in this route. Read the condition as a predicate for dropping, not as a predicate for retaining. If the team has a parallel route to the new platform, apply the redaction there too. A separate pipeline does not inherit processors from another pipeline automatically.

For complex transformations, OTTL can make conditional logic more explicit. A transform processor might set a span status only when a specified attribute has a particular value. Keep statements short, use conditions that name the intended scope, and test both matching and nonmatching records. Start with a copied sample payload that includes missing attributes, unexpected types, and ordinary production values. Compare output to the policy before enabling the processor broadly.

Use the Collector's configuration validation command after editing the file. Validation detects configuration problems, but it does not prove the policy is correct. Run a staging Collector with test spans and inspect the output at a controlled receiver. Check both the redacted field and unrelated attributes, then test filter boundary cases. During rollout, watch processor error metrics, exporter failures, and the backend's received volume. Establish a rollback configuration that does not reintroduce the sensitive value.

### Comparison table

| Need | Suitable approach | Main risk to test |
|---|---|---|
| Remove one sensitive span attribute | Attributes processor with delete action | Another pipeline may still export the unredacted span |
| Change resource identity metadata | Resource processor | Mislabeling records can distort service ownership |
| Exclude a class of telemetry | Filter processor | Reversed predicate can drop the intended records |
| Apply conditional, multi-signal logic | Transform processor with OTTL | Expression errors or broad scope can alter data unexpectedly |
| Rename a metric or label | Metrics transform processor | Dashboards and alerts may still expect the old name |

A review should trace the policy through every relevant pipeline and exporter. If multiple routes share an exporter or split before the processor, document where the transformation occurs. The safest point is early enough to protect every downstream destination, while still preserving the data needed for local policy checks.

### Transformation review: a filter removes the evidence

A platform team deploys a processor update intended to remove an internal diagnostic attribute before export. Soon after, an alert based on `deployment.environment` stops grouping records by environment. Application traffic is steady, but the backend now shows many records without that attribute. The team considers three explanations: the SDK stopped setting the attribute, a filter removed more than intended, or a backend mapping changed during the same window.

The operator compares a sanitized sample at receiver ingress with a sample from the next observable stage. The input contains both `deployment.environment` and the diagnostic key. The output lacks both. SDK instrumentation is therefore still supplying the field, while the disappearance happens inside Collector processing. The processor configuration uses a condition broader than the intended key match. Backend ingestion counters remain stable, which also weakens the backend outage explanation. A configuration diff identifies the broadened condition introduced in the change.

The team narrows the condition to the diagnostic attribute and tests records with the target key present, absent, and paired with `deployment.environment`. The expected key disappears, the environment remains, and records without the target continue through the pipeline. They verify output with a local controlled exporter before checking the production backend. The change is rolled out to one gateway, then expanded after the alert query again returns distinct environment groups. The resolution preserves the privacy goal while restoring required operational context. The case demonstrates why processors should be validated against representative input and output, not merely accepted by configuration syntax.

:::predict An attribute exists in a sanitized receiver sample but is absent after processing. Which next comparison can identify whether the filter is too broad?
Compare representative records with and without the target key across processor output. Preserve a second required attribute in the same test to check collateral removal.
:::

:::warning Common pitfalls
- **Assuming a processor block is active.** Add it to the relevant pipeline in the intended order.
- **Using a filter to redact one field.** A filter drops the whole matching record; delete the field when preserving other data matters.
- **Reversing the filter predicate.** Verify with one record that should pass and one that should be dropped.
- **Redacting only one export path.** Inspect every pipeline that can send the signal.
- **Ignoring expression errors.** Decide whether failure should stop, drop, or pass data, then monitor that outcome.
- **Changing commonly queried names without impact review.** Check dashboards, alerts, and downstream consumers first.
:::

:::exam-lens Exam focus
- Select a processor based on whether the task is modification, filtering, enrichment, or metric renaming.
- Distinguish resource attributes from span or metric attributes.
- Interpret filter conditions as rules for dropping matching telemetry.
- Explain why processor order, pipeline scope, and error handling change outcomes.
:::

## Summary

- Processors can modify telemetry before export for quality, governance, cost, and security.
- The attributes and resource processors operate on different attribute scopes.
- Filter processors drop matching telemetry, so predicate direction must be checked.
- Transform processor statements use OTTL and should be tested with boundary cases.
- Every export route needs the intended transformation in its own pipeline.
- Validate configuration and separately test the resulting data and delivery.
