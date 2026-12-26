---
id: pde-l-3.3
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.3]
lang: en
title: "Using a data lake: Cloud Storage layout, zones and file formats"
summary: "Object prefixes are the lake layout and the billing boundary. Zones encode trust from immutable raw evidence to curated data. Columnar compaction makes cleaned zones readable by many engines. Lifecycle rules cool and expire data by zone automatically. Landing jobs enforce conventions so humans do not improvise them."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes in Cloud Storage (Google Cloud)"
    checked: 2026-12-10
    expect: ["storage classes"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object lifecycle management (Google Cloud)"
    checked: 2026-12-10
    expect: ["lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A sports media group lands clickstream files, broadcast logs, and partner feeds into one bucket with names like final_v2_REAL.csv. Analysts cannot find authoritative data, engineers cannot tell test files from production, and storage bills grow because nothing expires. The lake engineer must impose a layout with raw, cleaned, and curated zones, naming conventions that encode date and source, columnar formats for analytical reads, and lifecycle rules matched to each zone until the bucket behaves like a governed lake instead of a shared drive.
:::

:::predict The raw zone contains 18 months of immutable partner files, the cleaned zone is queried daily by two engines, and the curated zone contains a weekly report snapshot. Storage spend rose 31 percent after the daily query job started scanning raw CSV. Which first change addresses the measured scan cost while preserving replay evidence?
Compact validated cleaned records into a columnar format and keep raw objects for replay under their own lifecycle policy. The daily scan points to format and zone choice, while deleting raw files would remove source evidence.
:::

## What you need to know

### Prefixes are the lake organisation

Cloud Storage buckets are flat. Object names with slash separated prefixes create the folder illusion that tools and humans navigate. A sound pattern is gs bucket, zone, source, event date, then partitioned files, for example raw, clickstream, 2026, 12, 09. The prefix is metadata, so tools can list, filter, and bill by it, and lifecycle rules can act on the full prefix. Discipline beats cleverness: one convention documented and enforced by landing jobs, applied to every source including test data in its own zone. Exam stems describe lake chaos in naming anecdotes such as final versions and personal dumps. The fix they expect is a governed prefix scheme with zones, not a search tool layered over chaos. Search finds things. Layout prevents the loss in the first place.

### Zones separate evidence from interpretation

Lake zones encode trust. The raw zone holds immutable landed files exactly as received, with manifests. The cleaned zone holds typed, validated, deduplicated records in analytical formats. The curated zone holds contracted datasets that consumers may rely on, with owners and freshness promises. Promotion between zones happens through jobs with checks, never by copying files by hand. Test and development data live in separate zones or buckets so experiments cannot masquerade as production. The zone model mirrors warehouse layers while keeping files in object storage for engines beyond BigQuery. Exam options that mix raw dumps and consumer tables in one prefix fail the stewardship test. Zones are cheap to create and expensive to retrofit, which is why lake design starts there.

### Formats decide who can read efficiently

Columnar Parquet files compress well and let engines read only needed columns, which suits cleaned and curated analytical zones. Row oriented text and JSON landing formats suit raw evidence and streaming capture. Avro carries schema with records and suits event flows. Tiny files hurt every engine through listing and open overhead, so landing jobs compact small inputs into reasonably sized files during the cleaned stage. Partition folders by event date align with query pruning in engines that read prefixes. Format and layout decisions together decide whether the next engine, warehouse, or ML job reads the lake efficiently or rescans chaos. Exam stems that mention slow Spark jobs over millions of small CSV files expect columnar compaction and partitioning, not bigger clusters.

### Lifecycle rules keep the lake affordable

Object lifecycle management moves data between storage classes as it ages and deletes it at the end of its approved life. Raw evidence with a legal hold keeps a long life in standard storage. Cleaned intermediates cool to nearline or coldline after weeks. Curated tables follow consumer retention. Test zones expire aggressively. Rules attach to prefixes and ages, so the zone layout from the first section becomes the billing control automatically. Without lifecycle rules, lakes grow forever and retrieval surprises arrive when cold data is read for a one off audit. The exam pattern pairs zone design with lifecycle design. A lake answer that names zones without expiry, or expiry without zones, is half a design.

### Manifests and landing contracts for lake zones

Lake zones stay trustworthy when landing carries manifests recording source, extraction time, row or file counts, checksums where feasible, and producer version. Manifests let promotion jobs verify completeness before cleaned zones accept data, and they give auditors a chain from partner file to curated table. Landing contracts state naming, format, schema, delivery window, and rejection behaviour per source, owned by named stewards on both sides. Without manifests, engineers debug missing data by listing buckets during incidents. With them, reconciliation is a query comparing manifest expectations with landed reality. Exam stems about silent partial files and duplicate deliveries point at this evidence layer. Raw zone immutability plus manifests turns the lake start into an auditable boundary. The same manifests feed freshness metrics and absent data alerts, connecting lake design to process monitoring. Governance begins at the bucket edge, one documented delivery at a time.

## How it works in practice

The landing job writes immutable raw files under a dated clickstream prefix, and lifecycle rules expire test objects while cooling cleaned data. The commands below create the lake bucket and apply a lifecycle configuration file stored beside the job code.

```bash
gcloud storage buckets create gs://sports-lake-01 \
  --project=data-prod-01 \
  --location=us-central1 \
  --default-storage-class=standard
gcloud storage lifecycle set gs://sports-lake-01 lifecycle.json
```

The lifecycle file deletes test zone objects after fourteen days, moves cleaned intermediates to a colder class after ninety days, and leaves raw evidence untouched under its legal schedule. Analysts now start at the curated prefix, engineers debug in cleaned, and auditors verify raw manifests, with each audience reading a zone built for it. Storage cost per month falls as intermediates cool automatically, and naming arguments end because the landing job owns the convention. The bucket still works like object storage underneath, while humans finally experience a lake.

Adding manifests to every landing prefix, the media lake now reconciles file counts and record totals before promotion to cleaned. A truncated partner file quarantines automatically with checksum evidence attached, and the producer retransmits inside the delivery window. Analysts stop reporting missing evenings because promotion either verifies the manifest or refuses to publish. The quarterly audit walks manifests from curated tables back to partner deliveries without manual archaeology.

### Comparison

| Zone | Contents | Rules that protect it |
| --- | --- | --- |
| Raw | Immutable landed files with manifests | Write once landing, long retention |
| Cleaned | Typed validated columnar records | Compaction, cooling lifecycle |
| Curated | Contracted consumer datasets | Owner, freshness promise, expiry |
| Test | Experiments and fixtures | Aggressive expiry, no production names |

If a human cannot tell which zone a prefix belongs to, the layout has already failed. Convention plus enforcement beats intention.

:::warning Common pitfalls
- Landing production and test files under the same undocumented prefixes.
- Keeping raw dumps as the consumer dataset because cleanup never happened.
- Millions of tiny text files read by analytical engines nightly.
- No lifecycle rules, so intermediates bill at hot storage rates forever.
- Hand copying files between zones with no validation record.
:::

:::exam-lens Exam focus
- Organise buckets by zone, source, and event date prefixes.
- Promote through jobs from raw to cleaned to curated zones.
- Compact analytical zones into columnar files with date partitions.
- Attach lifecycle cooling and expiry rules per zone.
:::

## Summary

- Object prefixes are the lake layout and the billing boundary.
- Zones encode trust from immutable raw evidence to curated data.
- Columnar compaction makes cleaned zones readable by many engines.
- Lifecycle rules cool and expire data by zone automatically.
- Landing jobs enforce conventions so humans do not improvise them.
