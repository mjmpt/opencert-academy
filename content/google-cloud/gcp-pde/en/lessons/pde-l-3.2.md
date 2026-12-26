---
id: pde-l-3.2
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.2]
lang: en
title: "Planning for a data warehouse: BigQuery datasets, schemas and load design"
summary: "Projects, datasets, and locations encode residency and separation. Explicit schemas with modes are contracts, not suggestions. Load jobs, streaming, and query tables fit different feed rhythms. Immutable landing files make lineage and reconciliation possible. A warehouse plan includes operating checks, not only creation."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "Introduction to BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["BigQuery"]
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
A finance team is replacing a rack server warehouse with BigQuery. Three years of journal lines must land with an auditable schema, daily loads must finish before the close meeting, and auditors need to trace any number back to the source row. The engineer must lay out datasets, projects, and locations, define schemas with the right modes, choose load methods per feed, and set quotas so month end volume cannot break the daily promise. The warehouse plan is written before the first table is created.
:::

## What you need to know

### Projects, datasets, and locations structure the warehouse

BigQuery resources live in projects, datasets, and tables, and location decides where data resides and which regional capacity serves queries. A common layout places raw, staging, and curated datasets across projects by sensitivity, with locations chosen for residency and latency to compute. Dataset defaults can set default table expiration and encryption options, which reduces repeated settings. Naming carries meaning in a warehouse that lasts years: environment, layer, and grain belong in dataset and table names so nobody queries a test copy by accident. Exam stems mention data residency, separation of duties, or test data leaking into reports. Those phrases point at project and dataset structure with location discipline. Structure is decided once and billed forever, so the planning lesson treats it as architecture rather than housekeeping.

### Schema modes carry contract meaning

A BigQuery schema lists fields with names, types, and modes. NULLABLE allows missing values. REQUIRED rejects records without a value, which suits keys and amounts with known completeness. REPEATED allows lists, which suits nested source structures that consumers understand. Types carry precision and range, for example integer widths and numeric precision for money. Schema evolution adds fields compatibly and must respect downstream views that select explicitly. Writing schemas as explicit contracts, rather than accepting autodetected guesses from the first file, prevents a stray source change from redefining the warehouse. Autodetect has a role in exploration and file landing. Production curated tables deserve reviewed schemas versioned with the pipeline. Exam options that disable required mode everywhere, or accept any arriving structure, fail the audit traceability sentence in the stem.

### Load methods match feed rhythm

BigQuery accepts data through load jobs from files, streaming inserts, the Storage Write API, queries that create tables, and replication streams. Batch load jobs from Cloud Storage suit large daily files and are efficient and transactional per job. Streaming inserts suit low latency appends in smaller volume, with costs and quotas that differ from bulk loads. The Storage Write API supports high throughput streaming writes with exactly specified append semantics per stream. Query created tables suit transforming landed data directly, including ELT patterns. Planning assigns a method per feed by volume, latency, and failure behaviour. A month end journal file wants a load job with a quarantine path for bad rows. A click tap wants streaming with deduplication downstream. Stems describe feed rhythm precisely because the load method follows from it.

### Quotas, retries, and lineage by design

Warehouse reliability needs quota headroom for peak loads, load job retries bounded by file immutability, and lineage from source file to curated table. Landing files immutably with manifests lets the team prove which bytes produced a partition. Load errors route rejected rows to inspection instead of partial silent acceptance, because a load job that reports success with skipped rows breaks finance trust. Reconciliation queries after each load, comparing manifest counts with table counts, become part of the close routine. INFORMATION_SCHEMA views expose job history for troubleshooting, a topic the monitoring lessons develop. The warehouse plan therefore ends with operational checks, not with table creation. A plan that stops at schemas confuses building the warehouse with running it.

### Dataset defaults and table lifecycle governance

Warehouse hygiene compounds through defaults set once on datasets. Default table expiration removes scratch and debugging tables that otherwise bill and confuse auditors for years. Dataset access defaults and description standards ensure new tables inherit ownership expectations. Partition expiration on curated history aligns storage with regulatory retention without delete jobs. Naming standards applied through creation templates prevent the cryptic temp tables that later masquerade as finance sources. Exam stems mention forgotten test tables in production reports after the initial metrics looked correct. Defaults are the systemic fix because they govern tables nobody remembers creating. Governance by default also covers encryption options and labels that billing exports later depend on. A warehouse created table by table drifts. A warehouse governed by dataset defaults stays coherent as teams add hundreds of tables. Review defaults quarterly alongside quotas, since retention and access needs evolve as ruthlessly as data volume does.

## How it works in practice

The engineer creates the curated dataset in the required location, then defines the journal table schema explicitly with required key fields. The statements below create the dataset and a partitioned journal table ready for load jobs.

```sql
CREATE SCHEMA IF NOT EXISTS `finance-prod-01.curated`
OPTIONS (location = 'us');
CREATE TABLE `finance-prod-01.curated.journal_lines`
(
  journal_id STRING NOT NULL,
  account_code STRING NOT NULL,
  amount NUMERIC NOT NULL,
  posting_date DATE NOT NULL
)
PARTITION BY posting_date
```

The explicit schema rejects a file that arrives without account codes instead of silently nulling the money trail, and the date partition lets each daily load replace one slice. Manifest counts reconcile against the landed partition before the close meeting reads it. Auditors follow the chain from landing file through load job history to the curated partition, because every stage recorded its identifiers. The warehouse plan ends as an operated system rather than a created one.

Setting dataset defaults for the finance warehouse, the engineer applies thirty day expiration to scratch datasets, requires descriptions through creation templates, and aligns partition expiration with the seven year journal rule. A forgotten debugging table disappears on schedule instead of surfacing in audit season. New team tables inherit labels that monthly billing reports consume without manual tagging. The warehouse stays governable as table count triples, because defaults do the policing that reviews cannot.

### Comparison

| Warehouse layer | Purpose | Load method that fits |
| --- | --- | --- |
| Raw landing | Immutable source evidence | Timed batch load from files |
| Staging | Cleaned and typed records | Transform jobs with quarantine |
| Curated | Contracted finance tables | Partition overwrite or merge loads |
| Serving views | Consumer safe shapes | Views over curated tables |

Layers separate evidence from interpretation. Auditors start at raw landing and walk forward, so immutability there matters most.

```oca-lab
{
  "id": "pde-pde-manifest-partition-repair",
  "type": "branch",
  "title": "Reconcile the finance load before release",
  "prompt": "The immutable manifest lists 8,420,000 rows; the curated partition has 8,417,912 and the load log reports skipped malformed records.",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "The immutable manifest lists 8,420,000 rows; the curated partition has 8,417,912 and the load log reports skipped malformed records.",
      "choices": [
        {
          "label": "Accept the partition because the BigQuery load job returned success.",
          "verdict": "avoid",
          "outcome": "Evidence remains unresolved",
          "explain": "Job completion and business completeness are different signals. The manifest mismatch is concrete evidence that records are missing."
        },
        {
          "label": "Hold the partition from finance use, quarantine and inspect rejected rows, then repair and reconcile counts before release.",
          "verdict": "best",
          "outcome": "Controlled repair selected",
          "explain": "The measured 2,088-row gap is explained by skipped records. Release requires a complete, traceable repair.",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "After correcting the schema mapping, what should the operator verify?",
      "choices": [
        {
          "label": "Reload or merge the affected partition from the immutable input and compare accepted plus quarantined counts to the manifest.",
          "verdict": "best",
          "outcome": "Verification protects release",
          "explain": "This proves both the repaired output and the disposition of every source row."
        },
        {
          "label": "Compare only the total table size with yesterday and close the ticket if it increased.",
          "verdict": "avoid",
          "outcome": "Release evidence is insufficient",
          "explain": "Table growth cannot prove this date is complete or that rows were not duplicated. Use source-specific counts and partition evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Accepting autodetected schemas for regulated curated tables.
- Making every field nullable so broken feeds load quietly.
- Streaming huge batch files through per row inserts instead of load jobs.
- Placing datasets without regard to residency or query location.
- Skipping manifest reconciliation after each load.
:::

:::exam-lens Exam focus
- Structure projects, datasets, and locations for residency and duties.
- Use schema modes as explicit contracts with evolution rules.
- Match load methods to feed volume, latency, and failure shape.
- Reconcile every load against manifests with job history retained.
:::

:::predict A month-end load completed, yet the manifest lists 8,420,000 rows and the curated partition contains 8,417,912; the job log reports skipped malformed rows. What must happen before finance uses the partition?
Quarantine and inspect the rejected rows, reconcile the discrepancy with the source owner, then reload or repair the partition and verify manifest counts. Job success does not establish completeness when the explicit counts differ.
:::

## Summary

- Projects, datasets, and locations encode residency and separation.
- Explicit schemas with modes are contracts, not suggestions.
- Load jobs, streaming, and query tables fit different feed rhythms.
- Immutable landing files make lineage and reconciliation possible.
- A warehouse plan includes operating checks, not only creation.
