---
id: awsdeng-l-004
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-2
lang: en
title: Reduce AWS Glue ETL scans with partition-aware transforms
summary: Reduce analytical scan work with partition-aware layouts, and validate the effect with measured query behavior.

origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/aws-glue-programming-etl-partitions.html
  title: Managing partitions for ETL output in AWS Glue
  checked: '2026-12-13'
  expect:
  - loads only the partitions in the Data Catalog that satisfy the predicate expression
  - catalogPartitionPredicate option that uses partition indexes
- url: https://docs.aws.amazon.com/glue/latest/dg/aws-glue-programming-pushdown.html
  title: Optimizing reads with pushdown in AWS Glue ETL
  checked: '2026-12-13'
  expect:
  - push_down_predicate
  - DynamicFrame methods do not perform Amazon S3 projection pushdown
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
A travel company stores years of trip events in Amazon S3 under `year`, `month`, and `day` partitions. An AWS Glue job builds yesterday’s fraud features but reads the entire history and filters after loading. The job is expensive and misses its reporting window as data volume grows. The engineer needs to reduce input work without changing which records qualify, then publish output that downstream queries can use efficiently.
:::

## What you need to know

### Filter at the partition boundary

Partitioning groups files into directory paths based on selected key values. A catalog table might represent paths such as `year=2026/month=12/day=12/`. If a job needs only yesterday, reading the catalog table without pruning can enumerate and read far more data than necessary. AWS Glue supports `push_down_predicate` for S3 catalog sources. The predicate filters partition metadata before Glue lists the underlying files for matching partitions. This is different from reading every file and applying a Spark filter afterward: late filtering may reduce downstream rows but does not avoid the initial file scan.

Write predicates against actual partition keys and use the syntax expected by the option. For example, a source partitioned by year, month, and day can use a Spark SQL expression to select a date range. Confirm the partition values’ types and formatting. A string key such as `month='06'` is not identical to a numeric month value. Test boundary days, year changes, and late-arriving records. A predicate that accidentally excludes the first day of a month can produce a fast but incomplete job.

For very large catalogs, ordinary pushdown may still enumerate many catalog partitions before applying the filter. AWS Glue offers server-side partition pruning with `catalogPartitionPredicate` and Data Catalog partition indexes. This option uses a different expression syntax from `push_down_predicate`, so do not copy an expression between them without adapting it. Indexes add catalog configuration and should be justified by observed partition-listing overhead. They do not remove the need for a correct partition design.

Partition pruning is useful only when the source layout matches the filter. If the job filters by event date but the S3 table is partitioned only by ingestion date, the predicate cannot safely substitute one concept for the other. Event time describes when the activity happened; ingestion time describes when it arrived. A late event may belong to a past event-time interval while landing today. The business requirement determines which date defines the output and which partitions must be scanned.

### Distinguish partition pruning from column pruning

Pruning S3 partitions avoids listing and reading files outside the selected paths. It does not automatically mean that Glue reads only selected columns within the files. AWS notes that DynamicFrame methods do not perform Amazon S3 projection pushdown, so all columns in files that pass the predicate may still be read. If column-level scan reduction is important, examine the supported reader and file format behavior, and where appropriate use Spark DataFrame projections or a query engine that can prune columns from a columnar format. Verify the execution plan or measured input rather than assuming a filter expression saves every kind of I/O.

A DynamicFrame can be useful when records have inconsistent schemas and Glue transforms are part of the workflow. A Spark DataFrame provides familiar Spark SQL operations and schema behavior. Conversion between the two may be appropriate, but conversion does not make an incorrect partition predicate correct. Keep transformations explicit: filter the intended partitions, project or normalize columns, handle malformed records, and write the agreed output. Validate null handling and type conversions before optimizing runtime.

| Technique | What it reduces | What it does not guarantee |
| --- | --- | --- |
| `push_down_predicate` | Files in nonmatching S3 catalog partitions | Avoiding catalog partition listing overhead for huge catalogs |
| `catalogPartitionPredicate` with an index | Server-side selection among indexed catalog partitions | Correctness if the partition key or predicate is wrong |
| Column projection | Columns carried into later transformation stages, depending on reader support | Skipping columns for every DynamicFrame S3 read |
| Output partition keys | Data scanned by compatible downstream queries | Good performance if partitions are excessively small or uneven |

### Design output partitions for readers

After filtering and transforming, decide how to partition the output. Partition keys should match common query filters and have values with manageable cardinality. A daily output partition can support date-bounded analysis; adding a unique customer ID as a partition key can create a huge number of tiny directories and files. Partitioning is not a substitute for sorting, compaction, or a suitable file format. Consider the downstream query pattern and file sizes together.

AWS Glue DynamicFrame sinks support native output partitioning with `partitionKeys`. The job should ensure that partition columns exist in the outgoing frame and have normalized values. If an output is intended to replace a date partition, define overwrite semantics precisely and make retries safe. If the writer appends a second copy, consumers may double count. If the writer replaces too broad a prefix, it can erase other dates. Test with a disposable prefix and review the exact output path before production writes.

A crawler or catalog update can make new partition metadata available, but catalog visibility and data correctness are distinct concerns. Decide whether the job updates the catalog itself, uses a crawler, or writes through a table format with its own metadata. Do not assume that a partitioned directory is automatically present in every catalog table. Check that partitions are queryable after publication and that the schema reflects intended types.

## How it works in practice

The travel company’s source table is partitioned by event date. The daily fraud job receives a business date as an argument and derives a bounded predicate for that date. It logs the input date, predicate, source table, and expected output prefix. The job reads matching partitions using `push_down_predicate`, then projects the columns needed by the model, normalizes timestamps, rejects records with invalid keys into a quarantine path, and calculates features. Its output uses a date partition plus a region key because analysts commonly filter by both.

Before deployment, the engineer compares the optimized result with the former full-scan result for several historical days, including a month boundary and a day with late events. The row counts and key-level checks agree for the intended business rules. CloudWatch job duration and input bytes are compared across runs. When partition listing time remains high because the catalog contains millions of partitions, the team assesses an index and uses `catalogPartitionPredicate` with its distinct syntax. They add the index only after measuring the listing bottleneck.

The runbook prevents an operator from changing the requested business date during a retry unless the incident owner approves a backfill. A retry writes to the same date-specific destination with a documented replacement approach. The team validates that the output table exposes the new partition, checks file count and size, and confirms that a representative downstream query sees only one version of the day. If the partition layout changes, the catalog and consumer expectations are updated together.

:::predict A one-day job produces the right trips but reads a year of data. The transformation filters the date after loading the source. What experiment would distinguish a scan problem from a slow transformation?
Select the intended date partitions at the source, then compare input files, bytes and output keys on the same day. Fewer input bytes with identical results support the scan diagnosis.
:::

```oca-lab
{
  "id": "awsdeng-004-review",
  "type": "branch",
  "title": "Check a partition change",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The source path includes year, month and day. A proposed predicate selects only day 12. Which test matters?",
      "choices": [
        {
          "label": "Inspect selected paths across multiple months.",
          "verdict": "best",
          "outcome": "Repeated day numbers become visible.",
          "explain": "The day alone cannot identify one calendar date.",
          "next": "second"
        },
        {
          "label": "Count the workers assigned to the job.",
          "verdict": "avoid",
          "outcome": "The selected dates remain unknown.",
          "explain": "Worker count affects execution capacity."
        }
      ]
    },
    "second": {
      "prompt": "The full date selects fewer files, but a late trip is missing. What must the owner establish?",
      "choices": [
        {
          "label": "Compare arrival partitions with the trip timestamp.",
          "verdict": "best",
          "outcome": "The team can identify the needed late-arrival window.",
          "explain": "Storage dates and business dates may differ."
        },
        {
          "label": "Approve the change on scan savings alone.",
          "verdict": "avoid",
          "outcome": "The report omits a valid trip.",
          "explain": "A cheaper scan still needs complete results."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Applying a Spark filter after a full read and calling that partition pruning.
- Using event date predicates against ingestion-time partitions without accounting for late records.
- Copying Spark SQL syntax from `push_down_predicate` into `catalogPartitionPredicate` unchanged.
- Expecting DynamicFrame S3 reads to avoid reading unselected columns.
- Creating a directory for every high-cardinality key and producing many tiny files.
- Publishing a partition but failing to make its metadata visible to the query consumer.
- Retrying an append-style write and silently duplicating the day’s output.
- Measuring only total job time, without separating catalog listing, file input, transformation, and write stages.
:::

:::exam-lens Exam focus
- Choose partition keys that match common predicates and avoid excessive partition counts.
- Distinguish filtering partitions during the read from filtering rows after the scan.
- Use bytes read, row counts and elapsed time to compare the original and revised jobs.
:::

## Summary

- Use partition-aware reads to avoid scanning S3 paths that cannot contribute to a job’s result.
- `push_down_predicate` filters catalog partitions before file reads; partition indexes with `catalogPartitionPredicate` address catalog listing overhead at large scale.
- These options use different syntax and solve different costs.
- Validate date semantics, output partition design, schema, and retry behavior with representative data so a faster ETL job remains complete and reproducible.
