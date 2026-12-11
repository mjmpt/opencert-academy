---
id: dbx-l-4.8b
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.8]
lang: en
title: "AI Search index types and synchronisation in depth"
summary: "['Platform computed Delta Sync fits governed text that changes over time.', 'Self managed vectors shift embedding ownership to the team pipeline.', 'Direct access makes the caller responsible for index maintenance.', 'Vector space alignment between queries and stored vectors is mandatory.', 'Freshness failures follow from unowned sync and delete duties.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/ai-search
    title: "Databricks AI Search (Databricks docs)"
    checked: 2026-12-10
    expect: ["Databricks AI Search", "Delta Sync Index"]
  - url: https://docs.databricks.com/aws/en/ai-search/create-ai-search
    title: "Create AI Search endpoints and indexes (Databricks docs)"
    checked: 2026-12-10
    expect: ["Create AI Search endpoints and indexes", "Delta Sync Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Three indexes serve three corpora. Internal manuals change daily and must stay fresh automatically. A partner catalogue arrives as precomputed vectors nightly. A laboratory prototype needs manual upserts while experiments run. The team must choose index and sync patterns per corpus instead of forcing one pattern everywhere, and state the update duty each pattern creates.

## What you need to know

### Delta Sync with platform embeddings fits governed text tables

In this pattern the source table holds text, the index creation names an embedding model endpoint, and the platform computes vectors while a sync pipeline keeps the index aligned with source changes. The team owns source quality, keys, and embedding endpoint choice. Freshness follows source updates under the triggered pipeline behaviour. This is the default mental model for the chunk tables built in domain two. Exam stems describing text tables that must stay searchable as documents change point at this pattern. The operational duties are source governance, key discipline, and rebuilds when embedding choices change.

### Delta Sync with self managed vectors fits precomputed pipelines

Here the source table already carries vector columns computed by the teams own pipeline, perhaps with a specialised embedding model the platform endpoint does not offer. The index syncs those vectors and text metadata into the searchable structure. Ownership shifts: the team now owns embedding computation, model versioning, and vector column quality, while the platform owns serving and sync mechanics. The dangerous mismatch is query side vectors computed with a different model than the stored vectors. That mismatch must be prevented by configuration discipline and tested with labelled queries. Stems stating that vectors arrive precomputed are describing this ownership split precisely.

### Direct vector access puts update duties on the caller

Direct access patterns require the application to maintain index contents deliberately, inserting, updating, and deleting vectors through the client as external state changes. Automatic alignment with a source table is absent, so freshness is only as good as the callers update code and schedule. The pattern suits prototypes and externally owned vector stores where automatic sync has nothing to attach to. It also concentrates failure modes in caller code: missed deletes resurrect dead evidence, and duplicate upserts corrupt ranking. Exam stems describing manual maintenance duties and prototype data flows point at this pattern and expect its risks to be named alongside its flexibility.

### Full text and hybrid indexes change the query contract

Some indexes serve keyword style full text search over synced text columns rather than vector similarity, and query calls can request hybrid behaviour that combines vector and keyword signals. Creation parameters such as index subtype and columns to sync define that contract, and query parameters such as query type select it at runtime. A design that needs exact term matching for codes and identifiers should state where lexical matching happens instead of assuming vectors handle it. Retrieval quality guidance covers hybrid choices and metadata filtering as tuning levers. Matching index subtype to query needs is part of configuration, covered next door in the following lesson.

## How it works in practice

The example lists the three ownership patterns as data a design review can check per corpus. Each row assigns who computes vectors and who must remember updates.

```python
PATTERNS = {
    'delta sync platform embeddings': 'platform computes vectors, sync follows source',
    'delta sync self managed vectors': 'team computes vectors, index syncs stored vectors',
    'direct vector access': 'caller maintains index contents explicitly',
}
```

Assign each corpus in the scenario to a row. Manuals are governed text changing daily, so platform computed Delta Sync fits and sync duties stay with the platform pipeline. The partner catalogue arrives precomputed, so self managed vectors fit and the team owns embedding provenance. The laboratory prototype lives outside governed tables, so direct access fits its exploratory duties honestly, missed delete risk included. Forcing one pattern across all three corpora would misassign ownership somewhere. Exam questions present exactly such mixed corpora and reward per corpus ownership reasoning. State who computes vectors, who syncs, and who deletes, for each index separately. Promotion between environments should move a registered artefact, not a rebuilt copy. Register once, evaluate the registered version, and promote that same version while keeping the prompt and index it was evaluated with. A rebuild during promotion can silently change a dependency and invalidate the evaluation that justified the release. If a stem offers a choice between rebuild and promote, promote is the disciplined answer in this domain. Deployment reviews should rehearse the boring operations before the exciting launch. Test rollback of the model version, the prompt alias, and the index binding separately, and then test rolling back the coherent set together. Confirm that logs from the previous version remain queryable after rollback, because incident analysis needs both sides of the boundary. Verify that permissions still deny restricted users on the rolled back path, since emergency access grants made during launch have a habit of becoming permanent. A team that has rehearsed these motions restores service in minutes. A team rehearsing them for the first time during an executive visible incident will learn them at full price. Deletion drills deserve scheduled practice for every sync pattern. Remove a test document from the source, run the pattern duties for that index class, and query until the content is provably absent, recording how long each pattern took to converge. Automatic sync patterns should converge through their pipelines, while direct access patterns converge only when caller delete code runs correctly. The drill exposes missed delete bugs and stale replica surprises while the document is synthetic. Legal takedown readiness from domain five depends on this drill being boring. Exam stems about withdrawn content still retrieved are asking whether deletion duties were ever rehearsed for the chosen pattern.

### Comparison

| Pattern | Vector owner | Update duty owner |
| --- | --- | --- |
| Delta Sync, platform embeddings | Platform, from the named embedding endpoint | Sync pipeline follows the source table |
| Delta Sync, self managed vectors | Team pipeline writes vector columns | Team recomputes vectors, sync follows source |
| Direct vector access | Caller application or prototype code | Caller upserts and deletes explicitly |

Freshness guarantees follow ownership. Automatic sync patterns and manual patterns fail in different ways.

## Common pitfalls

- Forcing one index pattern across corpora with different vector ownership realities.
- Computing query vectors with a different model than stored self managed vectors.
- Assuming direct access indexes stay fresh without caller maintained deletes.
- Choosing platform embeddings for a corpus whose specialised vectors already exist.
- Ignoring hybrid and full text contracts when exact identifiers must match lexically.

## Exam focus

- Assign each corpus a sync pattern by vector ownership and update duty.
- Keep query side embedding aligned with stored vector provenance.
- Name missed delete and duplicate upsert risks for direct access patterns.
- Match full text, vector, or hybrid contracts to the query needs stated.

## Summary

- Platform computed Delta Sync fits governed text that changes over time.
- Self managed vectors shift embedding ownership to the team pipeline.
- Direct access makes the caller responsible for index maintenance.
- Vector space alignment between queries and stored vectors is mandatory.
- Freshness failures follow from unowned sync and delete duties.
