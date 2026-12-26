---
id: gdp-l-004
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-1.2
lang: en
title: Choose a durable format for a regional sales feed
summary: Compare formats by schema, query pattern, interoperability, and retention needs.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/loading-data
  title: Introduction to loading data (Google Cloud)
  checked: '2026-12-13'
  expect:
  - batch load
  - Avro, CSV, JSON, ORC, or Parquet
- url: https://docs.cloud.google.com/bigquery/docs/external-tables
  title: Introduction to external tables (Google Cloud)
  checked: '2026-12-13'
  expect:
  - without loading it into BigQuery storage
  - users need permissions on both the external table and the external data source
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
A retail analytics team receives daily exports from 240 stores. The files arrive in Cloud Storage, and the analyst who owns the dashboard reports that some dates load while others fail. The current feed mixes comma separated text, nested JSON, and a spreadsheet export renamed with a `.csv` suffix. The data lead must identify a stable representation and decide whether the files should be loaded into BigQuery or queried in place.
:::

## What you need to know

### Format describes more than a filename

A filename extension is a hint, not proof of the bytes or schema inside a file. A CSV file represents rows and delimited fields. Its delimiters, quoting, headers, null conventions, and encoding must be compatible with the load configuration. CSV is convenient for flat interchange, but it does not represent nested or repeated fields in BigQuery's CSV loading path. A spreadsheet saved as CSV can also change date and decimal representations according to export settings.

Newline-delimited JSON stores one JSON object per line. This makes records separable for ingestion and can represent nested objects. The source still needs a consistent structure across records. Avro, Parquet, and ORC are self-describing or schema-oriented formats suited to structured records. They preserve types more explicitly than a loosely specified text file. BigQuery load jobs support Avro, CSV, JSON, ORC, and Parquet from Cloud Storage. Choose based on the producer's output and the downstream schema, not on a general claim that one format is always best.

A data structure is the organization of fields and records. A flat record might contain `store_id`, `sale_date`, and `net_amount`. A nested record can put address fields under `store`, while a repeated field can hold multiple items within one sale. Before selecting CSV, check whether the source includes nesting or repeated values. Flattening may be possible, but it is a transformation decision. It can expand rows, duplicate parent values, and affect later aggregation.

### Load a copy or query the source

A BigQuery load job copies records into BigQuery-managed table storage. That gives analysts a managed table for repeated queries and downstream transformations. A load can create a table, append data, or overwrite a table depending on the selected destination action. Those choices have different consequences. A daily append requires a reliable partition or deduplication strategy; a blind overwrite can remove earlier dates.

An external table keeps data in its source system and provides a BigQuery table definition for querying it. This avoids an initial copy and can be useful for occasional exploration or data that should remain in Cloud Storage. Query results depend on the external files and their availability. External access also requires permissions to both the BigQuery table definition and its underlying source, unless a different documented access model applies. For Cloud Storage external tables, Google documents location colocation requirements between the bucket and the BigQuery dataset.

### Choose from the question the analyst needs answered

For a weekly report over stable historical sales, loading once into a partitioned analytical table is usually easier to govern and query repeatedly. For a one-time inspection of a newly arrived file, an external table can test the structure before committing to a load. An external table is not automatically a permanent archive or a data-quality control. A load job does not repair malformed records simply because the destination is BigQuery.

## How it works in practice

The data lead first asks the producer for a representative raw file and schema contract. They inspect several lines, including a record with multiple purchased items, a missing optional field, and a non-ASCII store name. They compare the actual content with the extension. The producer's file turns out to be newline-delimited JSON with nested `store` and repeated `items` fields, not CSV.

The team records the ingestion decision in the ticket. The target dataset is in the same location as the staging bucket. A one-day sample is loaded to a scratch table, then the team compares row counts, null rates, and sums by store with the producer's control totals. This is a validation step, not a Google-enforced guarantee. If the sample is wrong, stop before automating the daily load.

For a flat CSV file, a load configuration might look like this conceptual command:

```sh
bq load \\
  --source_format=CSV \\
  --skip_leading_rows=1 \\
  analytics.sales_stage \\
  gs://retail-landing/daily/sales-2026-12-13.csv \\
  store_id:STRING,sale_date:DATE,net_amount:NUMERIC
```

The team verifies the exact CLI options for its installed `bq` version and uses a disposable dataset before a production run. `--skip_leading_rows=1` is appropriate only when the file has one header row. The schema shown is for a flat CSV, not the nested JSON feed. For JSON, configure the source format and schema for the actual record structure instead of copying this command unchanged.

When a producer cannot change a problematic export immediately, an external table can help inspect it. The team creates the definition in a scratch dataset, queries a small date range, and checks whether field inference matches the contract. They then decide whether to retain external access or convert the validated feed into managed tables. If source files can be overwritten, the operational owner must establish immutability or another change detection process. The table definition alone does not freeze the source data.

## Comparison

| Choice | Useful when | Main review question |
|---|---|---|
| CSV load | Records are flat and the producer has a stable delimiter and schema | Are headers, quoting, nulls, and types consistent? |
| Newline-delimited JSON | Each line is a record and nesting matters | Do records follow a compatible structure? |
| Avro, Parquet, or ORC load | Producer supplies typed structured files | Does the file schema align with the target table? |
| External table | Exploration or querying data without an initial copy | Are source access and location requirements satisfied? |
| Managed BigQuery table | Repeated analysis and controlled downstream processing | Is append, overwrite, or partition behavior deliberate? |

## Choose a format from the consumer contract

A reporting team receives a daily export from a billing system and asks for a table that supports monthly totals and invoice-level review. The file is named `billing_2026_11.csv`, but the extension alone does not establish its encoding, delimiter, header behavior, quoting rules, or schema. The service ticket includes two files, a vendor manifest, and an example row with a customer identifier that begins with zero. The first task is to verify the file contract before choosing a storage or query pattern.

The analyst tests a controlled copy and finds that the header is present, amounts use a decimal point, timestamps include an offset, and the identifier is a string. A spreadsheet preview displays the identifier without the leading zero. That is evidence about the preview tool, not proof that the original file lost data. Inspect the raw text and the loaded schema. If the source itself contains the zero but the table stores a numeric type, the load configuration or schema inference needs correction. Preserve the identifier as text and compare a few approved records end to end.

A competing concern is whether the file should be queried in place or loaded into BigQuery. The daily report needs repeated joins with customer and product tables, stable performance, and a retained history. A managed table is a stronger candidate because the data must be integrated and analyzed repeatedly. If an analyst only needs a quick read of a large external object and avoids creating a managed copy, an external table may fit, subject to supported format and location requirements. The choice follows the consumer contract and operational needs, not the convenience of the first console option.

Consider format properties in context. CSV is readable and broadly supported but depends on careful handling of delimiters, escaping, headers, and types. Newline-delimited JSON can represent nested records but may require more complex query paths and consistent field structure. Columnar formats such as Parquet can support efficient analytical reads when the producer emits a compatible schema. A filename suffix is not sufficient validation. Confirm the actual encoding and supported load options in the product documentation, then test representative files.

The billing owner confirms that the monthly report must reproduce the value used by finance. The analyst compares source totals, loaded row count, distinct invoice IDs, null amounts, and sums by currency. They do not add amounts across currencies without a documented conversion rule. A sample with a correction invoice is checked because negative amounts may be legitimate credits. Treating every negative amount as invalid would erase valid business activity.

A safe load design keeps the raw object under the approved retention policy and writes parsed data into a destination dataset at a compatible location. The load job records the source object, schema version, run time, and reconciliation outcome. If a file fails validation, preserve the object and route the issue to the owner rather than replacing it with a partial table. For repeated loads, define idempotency so a retry does not duplicate a month’s invoices. The method may use a batch identifier or a controlled staging table; select it after checking the actual source guarantees.

A useful review compares three outcomes: raw object preserved, parsed table validated, and report metric reconciled. A successful load status only proves that the job completed according to its configuration. It does not show that the schema captured leading zeroes, that all expected rows arrived, or that totals align with the finance definition. Keep the evidence in the change record and have the report owner accept the result before replacing the existing source.

:::predict The raw CSV contains customer ID `02139`, but a preview tool and the loaded table show `2139`. What should the analyst check before declaring the source defective?
Inspect the raw object and compare its schema with the load configuration. If the source retains `02139`, correct the identifier type and reload a controlled sample as a string. A preview display alone does not prove that the source value was changed.
:::

```oca-lab
{
  "id": "gdp-l-004-billing-file-branch",
  "title": "Protect invoice meaning during a load",
  "prompt": "Use the raw file and consumer requirements to select a safe load decision.",
  "start": "filecheck",
  "nodes": {
    "filecheck": {
      "prompt": "A raw billing CSV contains customer ID `02139`, while the inferred table schema stores it as integer `2139`. What is the next check?",
      "choices": [
        {
          "label": "Inspect the raw object and load schema, then test a controlled sample with the identifier typed as a string.",
          "verdict": "best",
          "outcome": "Identifier semantics are preserved and the source is checked directly.",
          "explain": "The raw value and inferred type must be compared. A string test determines whether schema inference removed the leading zero without changing production data.",
          "next": "reconcile"
        },
        {
          "label": "Edit the source CSV to remove leading zeroes so it matches the current table.",
          "verdict": "avoid",
          "outcome": "A potentially meaningful identifier is changed to fit an unverified schema.",
          "explain": "Identifiers are not quantities. Altering the source can break matching and destroys evidence about whether parsing or inference caused the discrepancy."
        }
      ]
    },
    "reconcile": {
      "prompt": "The report needs repeat joins and retained monthly history. A test load preserves IDs and matches the manifest count. Which design should move forward for review?",
      "choices": [
        {
          "label": "Review a managed table design with an idempotent monthly load and documented reconciliation.",
          "verdict": "best",
          "outcome": "The proposed storage pattern matches repeated analytical use.",
          "explain": "Repeated joins and retained history support evaluating a managed table. The owner still reviews the load contract, duplicate protection, and totals before adoption."
        },
        {
          "label": "Use an external table because it avoids a load, without testing repeated-query behavior or location compatibility.",
          "verdict": "avoid",
          "outcome": "A convenience choice ignores the stated consumer contract.",
          "explain": "External access can fit occasional reads, but it does not resolve repeated integration needs by itself. Format, location, performance, and retention requirements still need validation."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Trusting the suffix.** Inspect representative content and producer metadata before choosing a source format.
- **Treating CSV as nested data.** CSV loading does not support nested or repeated data; select a compatible format or define a deliberate transformation.
- **Assuming schema inference is a contract.** Validate inferred fields and types against expected records before scheduling ingestion.
- **Appending a full snapshot every day.** Decide whether the feed is a snapshot or a delta and prevent duplicate business records.
- **Using an external table as a copy.** It references data in place, so source changes and access remain relevant.
:::

:::exam-lens Exam focus
- Identify the suitable format for flat, nested, and typed structured records.
- Distinguish loading data into BigQuery from querying it through an external table.
- Recognize that file extension alone does not establish content or schema.
- Connect the ingestion method to repeat-query needs, source stability, and validation requirements.
:::

## Summary

- BigQuery load jobs support Avro, CSV, JSON, ORC, and Parquet from Cloud Storage.
- CSV is a poor fit when records require nested or repeated fields.
- An external table exposes source data for query without first loading it into BigQuery storage.
- Check schema, source access, and locations before relying on an ingestion path.
- Validate a sample with control totals before turning a one-time load into a scheduled feed.
