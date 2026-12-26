---
id: dbde-l-009
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-7
lang: en
title: Land evolving JSON and opaque files in governed Delta
summary: Choose typed parsing, VARIANT, or binary landing for semi-structured and
  unstructured inputs.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/semi-structured
  title: Model semi-structured data (Databricks)
  checked: '2026-12-13'
  expect:
  - semi-structured data
- url: https://docs.databricks.com/aws/en/ingestion/variant
  title: Ingest data as semi-structured variant type (Databricks)
  checked: '2026-12-13'
  expect:
  - you can use the VARIANT type to ingest semi-structured data
- url: https://docs.databricks.com/aws/en/ldp/from-json-schema-evolution
  title: Infer and evolve the schema using from_json in pipelines (Databricks)
  checked: '2026-12-13'
  expect:
  - You want to enforce your data schema
  - VARIANT is particularly well-suited to holding data that does not need to be schematized
- url: https://docs.databricks.com/aws/en/query/formats/binary
  title: Read binary files (Databricks)
  checked: '2026-12-13'
  expect:
  - reads binary files and converts each file into a single record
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
A logistics platform receives JSON events from hundreds of partners. Most partners send the same shipment fields, but a few add nested attributes without notice. The data governance team wants the original payload retained for investigation, while analysts need reliable columns for shipment status and arrival time. A separate workflow receives scanned delivery documents that cannot be treated as JSON records. The engineering team must select a landing representation for both feeds.
:::

## What you need to know

### Semi-structured is still data with a shape

JSON, XML, and similar formats have nested values and may vary from record to record. A parser can convert those values into typed structures, but the team must decide how strictly to enforce the expected shape. A typed `STRUCT` gives downstream queries named fields and types. This improves validation and can support data skipping on individual fields, but malformed values or unexpected changes can fail processing or require an explicit rescue path. Flexible storage preserves variations, but consumers must inspect and cast values when they query them.

Databricks supports several patterns, including typed structures, JSON strings, maps and arrays, and the `VARIANT` type. Its guidance recommends storing data as Delta tables for downstream queries. `VARIANT` is available for JSON in Databricks Runtime 15.3 and above. XML and CSV support for VARIANT begins in later runtime versions, so check the format-specific version requirements before relying on them. VARIANT represents semi-structured objects, arrays, and scalar values, and supports path-based extraction. It is not a universal binary container for documents, images, or arbitrary file bytes.

### Preserve source evidence and expose useful fields

A bronze landing table often keeps source context such as ingestion timestamp, source system, file path, and payload. The payload can be a VARIANT value when JSON shape changes often and flexible access is needed. A separate silver table can project stable business fields into typed columns, validate values, and route malformed records for review. This separates preservation from interpretation. If a partner adds `delivery_window`, the bronze row can retain it while the silver transformation is updated through a reviewed change.

A raw JSON string also preserves source text and does not require preprocessing, but every query may need to parse the complete string. VARIANT uses an optimized encoding and is generally a better flexible representation in supported runtimes. Typed structs can be preferable when the shape is well understood and validation and read performance matter. Maps and arrays suit certain collections of many fields, though statistics and optimization characteristics differ. Make the choice based on the field stability, query patterns, and validation needs rather than assuming one type wins for every payload.

### Schema evolution has multiple owners

Ingestion schema, parser schema, streaming engine behavior, and destination table schema are separate components. An Auto Loader stream can discover a new field, while the Delta target still rejects the new column unless its schema evolution is enabled or updated. A parser may preserve or rescue values differently from the target. A deployment that changes only one component can still fail at the next boundary.

For structured `from_json` processing, schema inference and evolution can help keep a known contract current in a managed pipeline. This fits teams that want to review schema changes and enforce types. For a rapidly changing payload where fields are not yet modeled, parsing into VARIANT can avoid frequent schema edits. That flexibility does not make downstream data trustworthy by itself. Validate required fields, types, and business constraints before publishing curated tables. Keep invalid or unexpected values observable, and do not silently cast bad timestamps to null without a quality metric.

### Unstructured files need a separate landing pattern

A PDF, scanned image, or office document is not a nested record simply because it has metadata. Store the file or its bytes through an appropriate file ingestion path, commonly with a binary content column or governed volume-based workflow, and retain metadata such as path, media type, source, and ingestion time. Extracted text or derived fields belong in a later processing layer. This keeps the original evidence available when OCR or parsing logic changes.

The file location and the table serve different purposes. A table can track file metadata and processing state, while a volume can hold files that need to remain file-shaped. Unity Catalog permissions should govern both the file location and resulting tables. Avoid putting sensitive document content in job logs or broadly readable temporary locations. If the downstream use case is retrieval or search, preserve a stable reference from derived chunks back to the source file and define retention rules for both.

| Representation | Appropriate when | Tradeoff to manage |
|---|---|---|
| Typed `STRUCT` fields | Schema is known and validated columns are central | Requires preprocessing and deliberate schema changes |
| `VARIANT` | JSON fields change or remain partly unknown | Flexible queries need path extraction and validation |
| JSON string | Exact raw text preservation is the primary need | Parsing on reads can cost more and type information is absent |
| Map or array | Data is naturally key-value or collection shaped | Type rules and optimization behavior differ from columns |
| Binary file content or governed file storage | Input is a PDF, image, or other opaque file | Requires a separate extraction and retention workflow |

## How it works in practice

For partner events, create a bronze Delta table with source metadata and one VARIANT payload. Use an ingestion method suited to the arrival pattern, such as Auto Loader for a large and growing object-storage file population. Parse each valid JSON event into VARIANT, preserve its origin, and write records incrementally. A silver transformation extracts the stable shipment identifier, event time, and status into typed fields. It validates that the identifier exists and that the time can be interpreted. Records that fail those checks are written to a restricted quarantine table with a reason code.

A simplified SQL illustration shows the separation between flexible landing and typed projection:

```sql
CREATE TABLE logistics.bronze.partner_events (
  received_at TIMESTAMP,
  source_file STRING,
  payload VARIANT
);

CREATE TABLE logistics.silver.shipment_events AS
SELECT
  payload:shipment_id::STRING AS shipment_id,
  payload:event_time::TIMESTAMP AS event_time,
  payload:status::STRING AS status,
  received_at,
  source_file
FROM logistics.bronze.partner_events
WHERE payload:shipment_id IS NOT NULL;
```

This illustrates field access, not a complete production pipeline. The team should verify casting behavior and SQL syntax for its runtime, define how invalid casts are detected, and record rejected rows rather than relying only on a filter that discards them. If events contain a stable contract and malformed input must fail early, a typed `from_json` schema may be preferable. If partner schemas evolve frequently and analysts need the full evolving object, VARIANT can be the better bronze representation while curated tables stay typed.

For delivery documents, ingest the file as binary or retain it in an approved Unity Catalog volume, then write a metadata row containing the relative path, source partner, checksum if available, and processing state. A document extraction task reads that governed object, produces text or structured metadata, and writes the derived result to a separate table. If extraction is retried, the pipeline can identify whether the same source file was already processed without overwriting the original. Apply access controls based on who may read document contents, not only who may query derived text.

### Validate evolution before changing consumers

When a partner introduces a new nested field, first inspect representative payloads and compare the new field's type and meaning. Determine whether it is optional, whether it contains sensitive information, and whether a conflicting type already exists in some records. Update the silver model only after establishing its semantics. If using a typed parser, evolve its schema and the target table schema through a controlled change. If using VARIANT, the bronze landing may continue while consumers remain unchanged, but tests and quality checks should still flag unexpected changes that affect published metrics.

A schema change can also be a rename or type shift. Treat a renamed field as a new field until the team has confirmed equivalence and migration needs. Converting a string timestamp to a timestamp type should define timezone assumptions and behavior for invalid values. A source may send an integer in one region and a string in another. Flexible ingestion can preserve those cases, but downstream casting must make the resolution explicit. Keep a sample of problematic records under appropriate access controls so fixes can be verified without requiring a replay of the entire source.

For high-value feeds, track counts by parser outcome: valid, missing required field, invalid type, and unknown schema. Alert on changes in those ratios. A pipeline that remains green while sending half of its rows to quarantine is not healthy. Include table permissions in the review so analysts can query curated data without gaining broad access to raw payloads or source documents. This is how governed landing can coexist with flexible input formats.

:::predict A JSON field changes from a number to a nested object. The source also supplies image files. Should the team force both inputs through the old numeric parser?
Preserve the original payloads and capture the schema mismatch for review. Keep binary content separate from JSON parsing and link it to the record using stable file identifiers.
:::

:::warning Common pitfalls
- **Assuming VARIANT means schema validation.** Add explicit checks in curated transformations.
- **Using VARIANT for PDFs or images.** Use a file or binary landing pattern for opaque content.
- **Evolving the parser but not the Delta target.** Configure or alter each schema boundary deliberately.
- **Keeping only extracted columns.** Preserve source context when audit and reprocessing needs require it.
- **Dropping malformed rows through a filter without recording them.** Route failures to a controlled quarantine and measure them.
- **Exposing raw payloads to every consumer.** Grant curated tables and raw landing separately.
:::

:::exam-lens Exam focus
- Select VARIANT for flexible semi-structured JSON and typed fields for stable validated schemas.
- Recognize format and runtime support requirements for VARIANT.
- Explain why parser, ingestion, and Delta target schemas evolve independently.
- Distinguish semi-structured records from opaque unstructured files.
:::

## Summary

- Land semi-structured and unstructured inputs in Delta-backed, governed patterns suited to their shape.
- VARIANT supports flexible semi-structured values in supported runtimes; typed structures enforce a known contract.
- Preserve source context, then publish validated typed fields for downstream use.
- Schema evolution must be configured at each component and verified at write boundaries.
- Keep raw payload and file permissions narrower than access to curated outputs.
