---
id: pde-l-1.3
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.3]
lang: en
title: "Flexibility and portability: open formats, schema discipline and loose coupling"
summary: "Open columnar formats let more than one engine read the same history. Schemas belong beside the data, versioned like code. Interfaces between stages are what make engines replaceable. Parameters carry environment facts, code carries logic. Portability is decided at design time, not during the exit."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes in Cloud Storage (Google Cloud)"
    checked: 2026-12-10
    expect: ["storage classes"]
  - url: https://cloud.google.com/bigquery/docs/schemas
    title: "Specifying a schema in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["schema"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A logistics company built its entire lake on a proprietary file layout inside one vendor tool. The tool is being retired, and the company discovers that reading three years of history requires the old licenses, the schema lives only in application code, and every source change breaks a hardcoded query. Leadership asks for a rebuild that can move between engines and clouds later. The data engineer must choose portable formats and schemas, decouple jobs from addresses and credentials, and parameterize the pipeline so the next migration is a configuration change rather than a rescue project.
:::

## What you need to know

### Open formats travel with the data

File formats decide how portable stored data is. Columnar formats such as Parquet and Avro store typed values with embedded schema information and are readable by many engines, while a proprietary binary layout readable by one product ties history to that product. The trade is not free: columnar files suit analytics scans and compression, row formats suit transactional capture, and tiny files hurt every engine regardless of format. Portability work therefore combines format choice with file discipline, reasonable file sizes, and a partition layout that other engines can prune. In Google Cloud terms, landing files as Parquet in Cloud Storage with a documented schema lets BigQuery external tables, Dataproc Spark jobs, and a future warehouse read the same objects. Exam stems that mention vendor exit, multi cloud strategy, or rewriting queries after a tool change are pointing at format and schema portability first, before any discussion of compute.

### Schemas as contracts, not code accidents

A schema is the contract for structure: field names, types, nullability, and meaning. When the schema lives only inside a transform script, every consumer guesses, and every upstream change breaks the pipeline in production. Portable designs store the schema beside the data, version it, and state which changes are compatible. Adding a nullable column is usually compatible. Renaming a column, changing a type, or tightening nullability breaks readers and needs a migration plan. BigQuery schemas state mode per field, and scheduled or streaming writers must respect them. Avro and Parquet files carry their own schema, which helps but does not remove the governance need, because two files can carry similar schemas with different meanings for the same field name. The exam pattern is consistent: the option that versions schemas, validates on write, and treats breaking changes as migrations beats the option that infers structure at read time and hopes.

### Loose coupling through interfaces

Portability improves when components connect through stable interfaces instead of shared internals. A pipeline that reads from a named topic, lands objects under a documented prefix, and publishes a contracted table can change runners without changing neighbors. Hardcoded project ids, bucket paths, regions, and credentials inside job code are the opposite: each environment change becomes a code edit and a redeploy. Externalized configuration, secret references, and parameter files break that coupling. Pub/Sub topics and subscriptions are a coupling boundary for event flows, datasets are a boundary for analytical flows, and versioned APIs are a boundary for operational flows. The cost of boundaries is real, because each interface needs ownership and versioning discipline. The benefit appears at change time: swapping Dataflow for Spark, or BigQuery for another warehouse, touches one adapter instead of every consumer. Stems emphasizing future flexibility, adding a second cloud, or replacing an engine are testing whether the design isolates change behind interfaces.

### Parameterize the pipeline inputs

A flexible pipeline treats environment specifics as parameters: project, location, bucket, dataset, date window, and resource sizing. Parameters arrive from deployment configuration, not from constants buried in transform code, so the same tested artifact promotes from development to production unchanged. Good parameter discipline also supports backfills, because the date range becomes an invocation argument rather than a code edit made under pressure. The failure mode is a pipeline that works in the development project by accident and fails in production on a hardcoded location or a test bucket. Exam options often differ only in where values live. Choose the design that externalizes configuration, injects secrets by reference, and versions the pipeline artifact, ahead of designs that clone code per environment. Portability is mostly the habit of banning environment facts from code, applied consistently.

### Compatibility rules for schema evolution

Portable schemas survive because compatibility is governed, not because change stops. A useful rule set classifies changes by reader impact: adding a nullable field is compatible for existing readers, adding a field with a default is compatible for writers, renaming or retyping requires a new schema version with dual publication during transition. Registry style discipline assigns each schema an owner, a version, and a compatibility mode that pipelines enforce at write time. Consumers pin reads to contract versions and migrate deliberately, so a source change becomes a scheduled upgrade rather than a midnight breakage. Deleting fields needs a longer runway because forgotten consumers surface on month end paths. Exam answers that welcome any source change with autodetect fail exactly here: flexibility means absorbing compatible change cheaply and controlling breaking change explicitly. The format carries the schema, but governance decides which schemas may exist. Teams that publish their compatibility rules with the dataset get predictable evolution across engines and vendors, which is the portability dividend stated operationally.

## How it works in practice

The rebuilt lake lands Parquet files with recorded schemas, and BigQuery reads them through an external table definition kept in version control. The statement below defines that external table over the landed prefix, with the schema stated explicitly instead of inferred.

```sql
CREATE OR REPLACE EXTERNAL TABLE `data-prod-01.lake.shipments_ext`
OPTIONS (
  format = 'PARQUET',
  uris = ['gs://logistics-lake-01/shipments/*/*.parquet']
)
```

Because the schema and location live in a deployable definition rather than in a notebook, the same files can be registered in another engine by recreating the external definition, and consumers keep querying a stable dataset name. A vendor exit becomes a repointing exercise: copy or move objects, register the schema, validate row counts, and switch the dataset. The format and contract work done during the rebuild is what makes that later move boring, which is exactly the point of designing for portability.

The logistics rebuild publishes schema v2 with a new nullable depot code while keeping v1 fields intact for two quarters. Writers validate against the registry mode, readers pin v1 until their migration sprint, and a contract test fails a proposed rename before it reaches landing. When the tool exit arrives, the new warehouse reads v2 Parquet directly with no reverse engineering, because versions and meanings travelled with the files. The compatibility policy, one page long, becomes the document new source teams read before proposing structural changes.

### Comparison

| Architectural choice | Portable version | Locked in version |
| --- | --- | --- |
| File layout | Parquet with documented schema | Proprietary binary readable by one tool |
| Schema location | Versioned beside the data | Buried in transform code |
| Connections | Named topic, dataset and table contracts | Hardcoded paths between jobs |
| Configuration | Parameters and secret references | Project and bucket constants in code |

Ask what a new engine would need on day one. If the answer is reverse engineering, the design is locked in, whatever the diagrams claim.

:::predict A downstream team reports that a daily Parquet export changed its nested field from an integer to a string. The file path and table name are unchanged, and the producer says its deployment passed. Which evidence should settle whether this is compatible?
Compare the published schema contract and the actual field type, then identify the producer version and affected partitions. An unchanged path does not imply an unchanged interface. If the contract permits only an integer, restore that representation or publish a versioned compatible schema and coordinate consumers. Validate representative old and new records before switching readers.
:::

:::warning Common pitfalls
- Inferring schema at read time with no versioned contract.
- Choosing a format for write convenience that no other engine can read.
- Hardcoding project, region, and bucket values inside transform code.
- Treating a breaking schema change as a routine load instead of a migration.
- Many tiny files that make every engine slow regardless of portability.
:::

:::exam-lens Exam focus
- Prefer open, documented formats with explicit schemas for stored data.
- Treat schema changes as versioned contracts with compatibility rules.
- Isolate change behind topics, datasets, and parameters.
- Externalize environment facts so one artifact promotes everywhere.
:::

## Summary

- Open columnar formats let more than one engine read the same history.
- Schemas belong beside the data, versioned like code.
- Interfaces between stages are what make engines replaceable.
- Parameters carry environment facts, code carries logic.
- Portability is decided at design time, not during the exit.
