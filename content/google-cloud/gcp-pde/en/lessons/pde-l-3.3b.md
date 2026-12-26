---
id: pde-l-3.3b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.3]
lang: en
title: "Lakehouse patterns and lake governance: catalog, quality and access control"
summary: "Catalog entries with owners resolve rival dataset confusion. Quality signals must come from executed checks, not claims. Classification drives dataset and column access decisions. Open table formats separate storage from engine choice. Knowledge Catalog is the current name for the evolved Dataplex lineage."
origin: ai-draft
sources:
  - url: https://cloud.google.com/dataplex/docs/introduction
    title: "Knowledge Catalog introduction (Google Cloud)"
    checked: 2026-12-10
    expect: ["Knowledge Catalog"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "Introduction to BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["BigQuery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The sports lake now works technically, yet agents and analysts still struggle. Two teams publish rival clickstream tables, nobody knows which is authoritative, quality varies silently by source, and a new AI assistant invents joins because schemas carry no business meaning. The platform lead must add lakehouse discipline: catalog entries with owners and descriptions, quality checks with freshness signals, and access control per dataset, using the current Knowledge Catalog while treating older Dataplex and Data Catalog names as history.
:::

:::predict Two tables both claim to be the canonical clickstream source. The directory named “gold” has no owner and its freshness check has not run in 19 days; the other table has a named product owner and a passing daily quality record. Which one should the assistant recommend while the conflict is resolved?
Treat the owned table with current executed quality evidence as the provisional source, record the competing claim, and have the steward resolve the catalog entry. A folder label or an unexecuted quality claim is not evidence of authority.
:::

## What you need to know

### Catalog entries make assets findable and owned

A catalog indexes technical metadata such as schemas, locations, and lineage, then adds business meaning such as descriptions, owners, terms, and trust signals. Knowledge Catalog, which evolved from Dataplex Universal Catalog and before that Data Catalog, crawls BigQuery datasets and Cloud Storage structures so assets become searchable with context rather than filenames. The governance value is ownership: every curated asset names a steward who answers for freshness and quality, and consumers stop guessing between rival tables. Search without stewardship still leaves authority unclear, so catalog entries for curated assets require an owner and a description before publication. Exam stems that describe duplicate rival datasets and no way to choose point at cataloguing with ownership. The former names belong in a parenthesis once, because exam vocabulary may still say Dataplex while the current product page says Knowledge Catalog.

### Quality signals travel with the data

Quality checks measure completeness, uniqueness, validity, and freshness at the stage where data lands, and results publish beside the asset in the catalog. A clickstream table with a green freshness badge after a failed source feed is worse than no badge, so signals must derive from executed checks rather than producer claims. Profiling discovers schema drift and statistical anomalies, while rule based scans enforce stated expectations such as non null keys and plausible value ranges. Failed checks block promotion to the curated zone or downgrade the published signal, both visible to consumers. The lakehouse pattern combines file based storage flexibility with warehouse style quality gates before data is trusted. Exam options that catalog everything without quality signals create a searchable swamp. Options that gate promotion on checks create a trustworthy lake.

### Access control follows dataset sensitivity

Lake governance applies IAM at the bucket, dataset, and where supported column level, so raw identifiers stay restricted while curated aggregates serve broadly. Policy tags in BigQuery support column level security for sensitive fields, and catalog entries record the classification that justifies each restriction. Access requests route through owners recorded in the catalog, which turns permission questions into steward decisions with an audit trail. Sharing raw zones externally bypasses these controls and should fail review. The exam pattern pairs catalog ownership with access paths: find the asset in the catalog, read its classification, request access from its owner, and consume through the granted identity. Designs that grant bucket wide access because the catalog is public invert both halves.

### Open tables keep the lakehouse portable

Lakehouse architecture stores data as open table formats over object storage so multiple engines read and write governed tables with schema evolution and time travel style features. Iceberg is the prominent open table format in this space, with managed runtimes and catalogs integrating it in Google Cloud lakehouse offerings. The governance point for the exam is separation: storage in Cloud Storage, table semantics in the open format layer, catalog and quality context in the governance layer, and compute in engines that can be swapped. Portable schemas and formats, from the flexibility lessons, make that separation real. Proprietary table internals recreates the lock in the lakehouse era. Stems that ask for engine choice without migration usually hint at open formats and a catalogued table contract.

### Storing lakehouse trust without slowing producers

Governance layers fail when they tax producers more than the trust they create. Catalog registration, quality checks, and classification therefore attach to promotion paths and publishing defaults rather than to separate paperwork queues. A curated zone promotion job registers catalog entries, runs freshness and completeness checks, applies sensitivity tags, and records lineage as side effects of publishing. Producers experience one paved road that delivers consumer trust automatically. Exceptions route to stewards recorded in the catalog with expiry dates, keeping waivers visible and temporary. Exam scenarios describe governance bypassed because the official path was too slow, which is a design defect rather than a discipline defect. Measure promotion latency alongside quality outcomes, and keep the governed path the fastest route to consumers. Trust then scales with adoption instead of fighting it. Lakehouse discipline succeeds when governed publishing is easier than publishing raw files to a shared prefix.

## How it works in practice

The platform registers the curated clickstream dataset in the catalog, attaches owner and description, and publishes quality signals from the nightly checks. The SQL below records one quality result row that the catalog sync reads, showing the pattern of checks writing evidence beside data.

```sql
INSERT INTO `data-prod-01.governance.quality_results`
  (dataset_id, check_name, status, checked_at)
VALUES
  ('clickstream_curated', 'row_count_in_range', 'PASS', CURRENT_TIMESTAMP()),
  ('clickstream_curated', 'freshness_within_2h', 'PASS', CURRENT_TIMESTAMP()),
  ('clickstream_curated', 'primary_key_unique', 'PASS', CURRENT_TIMESTAMP())
```

Consumers now find one authoritative clickstream asset with an owner, a freshness signal, and a classification that explains its access policy. Rival test tables either graduate through quality gates or stay in the test zone without catalog trust badges. The AI assistant grounds its joins in catalog descriptions and lineage instead of inventing relationships. Lakehouse discipline did not change the storage underneath, it changed whether anyone can find, trust, and safely use what is stored.

Automating promotion side effects, the sports platform registers catalog entries and quality results whenever the cleaned to curated job publishes. Producer teams stop filing governance tickets because publishing through the job grants trusted status for free. An exception request for a temporary raw share routes to the named steward with a thirty day expiry recorded in the catalog. Adoption reaches every curated asset because the governed road is also the quickest.

### Comparison

| Governance layer | Artifact | Question it answers |
| --- | --- | --- |
| Catalog | Owned entries with descriptions | Which asset is authoritative? |
| Quality | Executed checks with status | Can consumers trust this freshness? |
| Access | Classification driven grants | Who may read which fields? |
| Open format | Portable table semantics | Can another engine read this safely? |

A lake without catalog, quality, and access layers is storage with better marketing. The exam rewards all four together.

```oca-lab
{
  "id": "sportslake-catalog-branch",
  "type": "branch",
  "title": "Resolve the clickstream source conflict",
  "prompt": "Use the case evidence to select the next administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Two clickstream assets have similar names. Asset A has a named steward, yesterday’s passing freshness and null checks, and documented schema. Asset B is in a “gold” prefix but has no owner and its last quality run is three weeks old. What should the ingestion team do before directing analysts?",
      "choices": [
        {
          "label": "Choose Asset B because “gold” is a stronger authority signal than current checks.",
          "verdict": "avoid",
          "outcome": "The report depends on an asset without recent checks.",
          "explain": "A gold label gives neither a check date nor an accountable owner."
        },
        {
          "label": "Use Asset A as the provisional documented source, record the conflict, and ask the steward to confirm canonical status.",
          "next": "followup",
          "verdict": "best",
          "outcome": "Analysts have a provisional source while the steward reviews the conflict.",
          "explain": "Current ownership and executed checks give Asset A stronger evidence; the prefix is only a naming convention. Escalation records the unresolved duplicate."
        }
      ]
    },
    "followup": {
      "prompt": "The steward confirms Asset A is canonical, but an assistant still suggests Asset B because its description contains the phrase “official clickstream.” What is the next durable correction?",
      "choices": [
        {
          "label": "Update catalog ownership and descriptions for both assets, mark Asset B as deprecated or noncanonical, and retain an auditable quality signal for A.",
          "verdict": "best",
          "outcome": "Both catalog entries now point consumers to the approved source.",
          "explain": "Catalog metadata and lineage help consumers and tools distinguish the source; immediate deletion could break known dependencies and erase useful history."
        },
        {
          "label": "Delete Asset B immediately without checking downstream lineage because the steward has decided.",
          "verdict": "avoid",
          "outcome": "Existing consumers of B could lose their input.",
          "explain": "The stewardship decision identifies the preferred asset. Check lineage and migrate dependencies before removal."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Cataloguing test assets with the same trust signals as curated ones.
- Publishing producer claimed freshness instead of executed check results.
- Granting bucket wide access because discovery is open.
- Locking curated tables into proprietary internals that block engine swaps.
- Leaving ownership blank, so rival datasets never get resolved.
:::

:::exam-lens Exam focus
- Use Knowledge Catalog entries with owners for authoritative assets.
- Gate curated promotion on executed quality and freshness checks.
- Apply classification driven access per dataset and column.
- Prefer open table formats for portable lakehouse semantics.
:::

## Summary

- Catalog entries with owners resolve rival dataset confusion.
- Quality signals must come from executed checks, not claims.
- Classification drives dataset and column access decisions.
- Open table formats separate storage from engine choice.
- Knowledge Catalog is the current name for the evolved Dataplex lineage.
