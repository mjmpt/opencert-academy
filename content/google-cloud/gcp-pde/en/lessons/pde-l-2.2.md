---
id: pde-l-2.2
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-2.2]
lang: en
title: "Building batch pipelines with Dataflow and managed Spark"
summary: "Dataflow batch fits managed Beam transforms with low operations. Managed Spark fits teams and libraries already invested in Spark. ELT with warehouse SQL suits relational transforms over landed data. Date parameterized runs make reruns and repairs routine. Quarantine plus file discipline keeps batch jobs healthy at scale."
origin: ai-draft
sources:
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Cloud Dataflow overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Dataflow"]
  - url: https://cloud.google.com/dataproc/docs/concepts
    title: "Managed Service for Apache Spark concepts (Google Cloud)"
    checked: 2026-12-10
    expect: ["Apache Spark"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retailer lands point of sale files in Cloud Storage every night and needs a cleaned, joined sales table by morning. The team debates two engines: a Dataflow batch job written in Beam, or a Spark job on a managed cluster. Both can do the work. The lead engineer must weigh code style, cluster operations, existing team skills, and the shape of the transforms, then build the chosen pipeline with tests and a rerun path for bad files.
:::

## What you need to know

### Dataflow batch in the Beam model

Dataflow runs Beam pipelines as managed batch or streaming jobs. In batch mode the runner reads a bounded source, applies transforms with automatic parallelism and retries, and writes sinks, while Google Cloud operates the workers and scaling. The programming model centers on bounded and unbounded collections, ParDo for per record logic, group by key style operations for aggregation, and windowing for time based slices. For a nightly file join, batch Beam fits well: the runner handles worker failures, data skew retries, and staging of large intermediate data without the team managing machines. The cost shape follows processing, with autoscaling workers that exist for the run. Exam stems that emphasize managed execution, minimal operations, and per record transforms with grouping point toward Dataflow. Stems that emphasize an existing Spark codebase and library ecosystem point the other way, which the next section covers.

### Managed Spark for existing Spark estates

Managed Service for Apache Spark, formerly Dataproc, runs Spark and Hadoop workloads on managed clusters. Spark brings a rich library ecosystem, DataFrame APIs, and machine learning libraries that many teams already know, plus connectors into BigQuery and Cloud Storage. The operational trade is cluster lifecycle: creating environments, choosing machine shapes, handling ephemeral clusters or persistent clusters, and tuning executor counts. For a retailer with Spark skills and custom libraries, that trade can be correct. For a team without Spark experience, Dataflow managed batch removes a whole operational surface. The exam does not crown one engine universally. It reads constraints: team skills, existing code, library needs, and operations appetite. Options that pick Spark solely because it is powerful, with no mention of skills or cluster operations, usually miss the stem clue. Options that match engine to team and workload pass.

### ELT versus transform before load

Batch architecture divides into extract, load, transform and the reverse order. Loading raw files into a landing table then transforming with SQL inside BigQuery, often called ELT, keeps transforms declarative, testable in SQL, and cheap to rerun because compute scales per query. Transforming before load suits heavy custom logic, format conversion, or records that must be rejected before storage. Nightly point of sale processing often blends both: Dataflow or Spark parses and cleans files, lands a staged table, and BigQuery SQL performs the joins and aggregations where the data already lives. The exam clue is where the heavy logic naturally sits. Pure relational joins over landed tables argue for SQL transforms in the warehouse. Exotic parsing, image work, or per record enrichment argues for a processing engine before load. Choose by transform shape, not by habit.

### Reruns, rejects, and file discipline

Batch jobs fail on bad files and late corrections, so the build includes a rerun path from day one. Files land immutably with date prefixes, each run is parameterized by business date, outputs overwrite or merge by partition, and rejected records land in a quarantine table with reasons instead of killing the run or vanishing. File discipline matters at scale: thousands of tiny files slow every reader, while oversized single files limit parallelism. Compaction into reasonably sized columnar files during the transform stage pays for itself in later query speed. The exam pattern pairs these mechanics with the engine choice. A managed runner with idempotent slice writes and a quarantine path beats a hand tuned job that crashes nightly on one malformed row. Reliability is built into the batch pattern, not bolted on after the first incident.

### Testing batch transforms before production runs

Batch pipelines earn trust through test design that mirrors production failure shapes. Fixture files cover empty inputs, duplicate business keys, late corrections, and files with encoding quirks, because each has caused a real morning outage somewhere. Contract tests assert output schemas, row count reconciliation, and key uniqueness for sampled dates. Rerun tests execute the same date twice proving idempotent slice results. Load tests at reduced volume verify that parallelism settings behave before month end scales them. The engine choice matters less than this test discipline, since Dataflow and Spark both execute flawed logic efficiently. Exam stems that describe nightly surprises despite green unit tests usually lack data oriented tests over fixtures. Build the fixture suite with the pipeline, version it beside the code, and run it in continuous integration on every change. Morning reliability then comes from evidence gathered during development, not from hope during the night window.

## How it works in practice

The retailer chooses a Dataflow batch job for parsing and cleaning, then BigQuery SQL for the join. The Python sketch below reads bounded text files, parses each line, and filters rejected records before the sink, with the landing prefix supplied as an option.

```python
import apache_beam as beam
import json

class ParseSale(beam.DoFn):
    def process(self, line):
        try:
            record = json.loads(line)
        except ValueError:
            return
        if record.get("sale_id") and record.get("store_id"):
            yield record

with beam.Pipeline() as pipeline:
    sales = (
        pipeline
        | "ReadSalesFiles" >> beam.io.ReadFromText('gs://pos-landing-01/sales/2026-12-09/*.json')
        | "ParseSales" >> beam.ParDo(ParseSale())
    )
```

Rejected lines fall out of the main flow at the parse step, and a production version routes them to a quarantine sink with the raw line attached. The parsed records land in a staging table keyed by business date, so a rerun for 2026-12-09 overwrites only that slice. BigQuery SQL then joins sales to stores and products for the morning table. The engine choice looks boring in hindsight, which is the sign of a fit: managed batch execution for parsing, warehouse SQL for relational work, and no cluster to babysit.

The retailer builds fixtures from anonymised historical files including the malformed batch that caused the original outage. Continuous integration runs parsing, join contract, and double run tests on every pull request, and a proposed join change fails its duplicate key assertion before reviewers see it. Month end dry runs at production scale in the test project catch a skew in one store category early enough to adjust partitioning. The first production week passes without manual intervention, which the team correctly attributes to fixtures rather than luck.

### Comparison

| Decision factor | Dataflow batch | Managed Spark |
| --- | --- | --- |
| Operations burden | Managed workers and scaling | Cluster lifecycle owned by the team |
| Best code fit | Beam transforms and SQL | Existing Spark and DataFrame code |
| Library ecosystem | Beam and client libraries | Spark MLlib and connector ecosystem |
| Cost shape | Workers exist during the run | Cluster shapes tuned per job |

Match the engine to skills and code already owned. Power without operators is a liability in the stem and in production.

```oca-lab
{
  "id": "pde-pde-batch-480gb-rerun",
  "type": "branch",
  "title": "Choose a reliable batch repair path",
  "prompt": "Daily 480 GB ledger feed, Dataflow skills available, no Spark dependency, dated idempotent output.",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "Daily 480 GB ledger feed, Dataflow skills available, no Spark dependency, dated idempotent output.",
      "choices": [
        {
          "label": "Start a streaming job and append all records into the existing table until totals look right.",
          "verdict": "avoid",
          "outcome": "Evidence remains unresolved",
          "explain": "The source is a daily batch and append retries can duplicate records. Streaming adds latency and complexity without evidence of a latency requirement."
        },
        {
          "label": "Run a parameterized Dataflow batch for the affected date, quarantine invalid rows, and replace that date partition after count reconciliation.",
          "verdict": "best",
          "outcome": "Controlled repair selected",
          "explain": "The dated file is batch sized and the team has no Spark estate to preserve. Partition replacement makes retry bounded and auditable.",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "The first partition reconciles except for 240 malformed records. What is the next action?",
      "choices": [
        {
          "label": "Keep the immutable source, inspect the reject set against the schema contract, correct the mapping, and replay the date idempotently.",
          "verdict": "best",
          "outcome": "Verification protects release",
          "explain": "The discrepancy is isolated to malformed rows. Contract review and a repeatable partition write repair the specific date without hiding rejects."
        },
        {
          "label": "Mark the run complete because the main output loaded and discard the reject details.",
          "verdict": "avoid",
          "outcome": "Release evidence is insufficient",
          "explain": "A successful job status does not make the finance feed complete. Discarding row-level evidence prevents reconciliation and diagnosis."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Choosing Spark when nobody on the team has run Spark clusters.
- Crashing the whole nightly job on one malformed file row.
- Rerunning by appending a fresh copy instead of overwriting the date slice.
- Landing thousands of tiny files and blaming the warehouse for slow reads.
- Doing relational joins in per record code when warehouse SQL would be simpler.
:::

:::exam-lens Exam focus
- Match Dataflow or managed Spark to skills, code, and operations appetite.
- Split parsing and enrichment from relational transforms by shape.
- Parameterize runs by business date with idempotent slice writes.
- Quarantine rejects with reasons instead of dropping or crashing.
:::

:::predict A daily 480 GB file lands in Cloud Storage, the team has no Spark libraries to preserve, and finance accepts a morning result rather than sub-minute latency; a retry must not duplicate yesterday’s output. Which processing plan best fits?
Use a parameterized Dataflow batch pipeline over the landed file, validate and quarantine rejected rows, and write idempotently by date partition. The evidence favors managed batch transforms, not low-latency streaming or a Spark cluster retained only for familiarity.
:::

## Summary

- Dataflow batch fits managed Beam transforms with low operations.
- Managed Spark fits teams and libraries already invested in Spark.
- ELT with warehouse SQL suits relational transforms over landed data.
- Date parameterized runs make reruns and repairs routine.
- Quarantine plus file discipline keeps batch jobs healthy at scale.
