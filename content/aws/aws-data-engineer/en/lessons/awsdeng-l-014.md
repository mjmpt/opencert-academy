---
id: awsdeng-l-014
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-4
lang: en
title: Govern schema changes across producers and consumers
summary: Use versioning and compatibility rules to release data contract changes safely.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/schema-registry.html
  title: AWS Glue Schema Registry
  checked: '2026-12-13'
  expect:
  - Requests to register new schema versions are checked against this rule
  - This compatibility choice is recommended because it allows consumers to read both the current and the previous
    schema version.
- url: https://docs.aws.amazon.com/glue/latest/dg/schema-registry-integrations.html
  title: Integrating with AWS Glue Schema Registry
  checked: '2026-12-13'
  expect:
  - Review the differences between the current and new schema
  - When the schema in the AWS Glue Schema Registry changes, you need to restart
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
A utility company receives meter readings through Amazon Kinesis Data Streams. One producer team wants to add a nullable `quality_code` field, while a second team maintains a consumer that transforms records into a curated table. A previous unannounced field rename caused a job failure, so the data platform team needs a controlled versioning and rollout process.
:::

## What you need to know

### A schema is a contract, not just a column list
A schema specifies the structure and format of records. It tells serializers and deserializers how to interpret fields and types. AWS Glue Schema Registry stores schemas and versions for supported integrations, including Kinesis Data Streams and Amazon MSK. A proposed change is checked against a compatibility rule.

Compatibility answers a directional question: which older or newer records can an application read? Backward compatibility means a consumer built for the newer schema can read data written using the previous version, under the schema format's rules. Forward compatibility means a consumer using the previous schema can read data written using the next version. Full compatibility checks both directions for adjacent versions. The `*_ALL` modes compare against all prior versions rather than only the latest checkpoint. These are not interchangeable labels. Choose a mode based on deployment order and how long older producers or consumers remain active.

AWS Glue Schema Registry describes `BACKWARD` as recommended for a common case where the application uses the most recent schema. It allows consumers to read the current and previous schema version, and its documented Avro examples include deleting a field or adding an optional field. A field that is required for every record can make rollout harder because old producers do not emit it. An optional field with a defined default or null interpretation gives consumers a planned behavior for records that lack it. Exact compatibility depends on the data format, so teams must check the schema format's rules rather than assume every field edit has the same result.

### Compatibility is scoped by version and rollout assumptions

The registry applies a compatibility rule when a new schema version is submitted, using a schema checkpoint. The initial version is the default checkpoint. The checkpoint can later be changed through the API under documented constraints. The console sets it to the latest version when editing the schema definition or compatibility mode. Know the comparison baseline before registering a breaking change.

The mode describes schema-level compatibility. It does not prove code handles every value, a Glue table is updated, or a job loaded the new contract. Keep integration tests, staged deployment, monitoring, and rollback planning. In a producer-first rollout, forward compatibility helps old consumers read new records. In a consumer-first rollout, backward compatibility helps new consumers read old records. Use full compatibility when both directions are required, subject to format rules.

### Catalog schemas and stream schemas are related but distinct

The AWS Glue Data Catalog can refer to a Schema Registry schema. A table created from an existing schema is bound to a version. Registering another version does not automatically update every table or job. Update the table after review. An incompatible referenced schema can cause jobs to fail. A Glue streaming job using the catalog table must be restarted after a registry schema change to reflect it.

Schema evolution is broader than streaming. A data lake may contain files written with different columns or types, and its table format, catalog, readers, and jobs affect interpretation. A registry does not rewrite historical files or change field meaning. Changing `temperature` from Celsius to Fahrenheit under the same name is structurally compatible but semantically dangerous. Use clear names, unit metadata, migration planning, and consumer tests.

### Plan the migration as a sequence
For a proposed change, classify it as an addition, removal, rename, or type or meaning change. Check independent deployment, old records, and replay needs. Select a mode for the overlap, register a candidate in a nonproduction workflow, test producers and consumers against both versions, then update catalog tables or jobs and deploy in a controlled order.
Renaming a field is commonly a removal plus an addition. A safer transition adds the new field, temporarily populates both fields, migrates consumers, and removes the old field only after its use ends. Assign ownership and a sunset condition. Use a distinct name when meaning or units change.

## How it works in practice

The meter producer currently emits `meter_id`, `observed_at`, and `reading`. The data team proposes an optional `quality_code`. The consumer writes a curated table and uses the new field only when present. The operator first confirms the format and the active compatibility setting in the registry. For an Avro contract, the optional field is represented with a union that includes `null` and a default value:

```json
{
  "type": "record",
  "name": "MeterReading",
  "namespace": "utility.telemetry",
  "fields": [
    {"name": "meter_id", "type": "string"},
    {"name": "observed_at", "type": "string"},
    {"name": "reading", "type": "double"},
    {"name": "quality_code", "type": ["null", "string"], "default": null}
  ]
}
```

The team uses this release sequence:

1. Review the current schema version, format, compatibility rule, and checkpoint. Record producers, consumers, and replay jobs using each version.
2. Submit the candidate as a new version through the team's controlled deployment process. The registry checks the version against the configured rule. A rejection is useful evidence that the planned deployment overlap is not supported; do not bypass it just to clear a pipeline.
3. Test serialization of records with and without `quality_code`. Test consumer handling for both forms, including null values and malformed records. Confirm that a consumer does not assume the field is always populated.
4. Update the Glue Data Catalog table only after reviewing the schema difference and confirming that downstream jobs can read the referenced version. Update transformation logic and output schema as a separately reviewed change.
5. Deploy the consumer before the producer when the selected compatibility approach and rollout plan require consumers to understand the new representation first. Monitor deserialization failures, job errors, rejected registrations, and records routed to error handling.
6. For a Glue streaming job consuming through a catalog table, restart it after the registry schema change. Confirm processing and output field behavior.
7. Retain the prior schema version and rollback instructions. If rollout fails, stop producer changes, return consumers to a tested version, and preserve records for replay.

| Change or mode | Compatibility question | Operational action |
| --- | --- | --- |
| Add optional field | Can consumers handle records with or without it? | Test both representations and defaults |
| Remove a field | Can new consumers read old records that still contain it? | Verify format rules and consumers that reference it |
| Rename a field | Is this effectively removal plus addition? | Use a staged dual-field migration where needed |
| BACKWARD | Can a newer consumer read the previous schema's data? | Upgrade consumers to handle old and new data |
| FORWARD | Can a previous consumer read data from the next schema? | Validate old consumers during producer-first rollout |
| FULL | Does the adjacent-version change work in both directions? | Still test code, catalog tables, and job deployment |

The acceptance checklist records field meaning, ownership, retention, privacy classification, and any historical backfill. Stable representation does not guarantee stable business meaning.

:::predict A producer adds a mandatory unit field to meter readings. New messages parse, but replaying yesterday's stream fails. Which test was missing?
Exercise the new consumer against retained records that lack the field. Define how to handle the older format without inventing a unit. Check both versions before changing the production reader.
:::

```oca-lab
{
  "id": "awsdeng-014-review",
  "type": "branch",
  "title": "Read a mixed stream",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Some older meters report different units. An old event has no unit. Which response protects the billing calculation?",
      "choices": [
        {
          "label": "Assume every missing unit is the newest default.",
          "verdict": "avoid",
          "outcome": "Older readings can be mispriced.",
          "explain": "The historical fleet used more than one unit."
        },
        {
          "label": "Use a verified meter mapping or hold the event for review.",
          "verdict": "best",
          "outcome": "Unresolved values stay out of billing.",
          "explain": "The device history determines whether a conversion is valid.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The mapping has been reviewed. What should the replay demonstrate?",
      "choices": [
        {
          "label": "Confirm that the process starts.",
          "verdict": "avoid",
          "outcome": "No retained reading has been checked.",
          "explain": "Startup does not exercise the historical format."
        },
        {
          "label": "Reconcile known readings from both formats with expected totals.",
          "verdict": "best",
          "outcome": "The test covers parsing and conversion.",
          "explain": "A parsed value can still represent the wrong quantity."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a successful schema registration as proof that all consumers work.** Run integration tests and update catalog tables and jobs that reference the version.
- **Confusing backward and forward compatibility.** Map the mode to which side deploys first and which schema each running consumer understands.
- **Renaming a field in place.** Plan it as removal plus addition and keep a staged transition when consumers deploy at different times.
- **Adding a required field without a rollout path.** Consider optionality and defaults, then test old and new producers and consumers.
- **Assuming the catalog or streaming job updates automatically.** Review the catalog version and restart Glue streaming jobs when required by the integration.
- **Changing a field's meaning while preserving its name and type.** Track units and semantics, and use an explicit transformation or new field name.
:::

:::exam-lens Exam focus
- Explain what a schema registry checks when a producer submits a new version.
- Select backward, forward, or full compatibility from producer and consumer rollout order.
- Recognize the risk of required fields, removals, renames, and semantic changes.
- Distinguish a registry version from a Glue Data Catalog table version and running job configuration.
- Include integration tests, deployment sequencing, monitoring, and rollback in an evolution plan.
:::

## Summary

- A schema is a producer and consumer contract that includes structure and data types.
- Compatibility modes define which adjacent or earlier versions applications should be able to read.
- The registry checks a proposed version against its configured rule and checkpoint.
- A successful registration does not automatically update catalog tables or running jobs.
- Additions, removals, renames, and semantic changes need an explicit migration sequence.
- Test both record versions and keep a rollback path before changing production streams.
