---
id: dbx-l-2.4
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-2.4]
lang: en
title: "Writing chunked text into Delta Lake tables in Unity Catalog"
summary: "['Chunk tables in Unity Catalog replace divergent notebook copies.', 'Stable keys make document refresh and withdrawal safe operations.', 'Validation belongs before the write, not after consumers complain.', 'Write mode is a consequence of key design and job scope.', 'Chunks inherit the sensitivity of their source documents.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/delta/
    title: "What is Delta Lake in Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Delta Lake"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
    title: "What is Unity Catalog (Databricks docs)"
    checked: 2026-12-10
    expect: ["Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Chunks now exist in notebook memory with text and metadata, but three teams need the same corpus for experiments, index builds, and evaluation. Copies in personal notebooks diverge within days. The engineer must define the operations and sequence that persist chunks as a governed Delta Lake table in Unity Catalog, with stable keys and a refresh path for changed documents.

## What you need to know

### Persist chunks as a governed table, not notebook state

Unity Catalog governs tables with catalog, schema, and table names, plus privileges that decide who may read or write. Delta Lake provides the table format Databricks manages for these workloads. Writing chunks into such a table turns a notebook artefact into a shared, queryable, permissioned asset that index builds and evaluations can consume identically. The sequence matters: extract, filter, chunk, attach metadata, then write with a defined mode. Writing before metadata is attached, or overwriting without keys, creates a table that looks complete and behaves badly on refresh. Exam stems citing divergent notebook copies point directly at this persistence step.

### Design keys before choosing a write mode

A chunk table needs a stable identity per chunk, usually a document identifier plus a chunk sequence within that document. Stable keys make refreshes safe: a changed document can replace its chunks, a withdrawn document can delete its chunks, and unchanged documents stay untouched. Without keys, overwrite mode is the only option and every refresh rebuilds everything, while append mode duplicates content on every run. Decide the key design before the write call, because the write mode is a consequence of the key design. Stems that describe duplicated answers after re-ingestion are describing missing keys, however the pipeline was written.

### Write in one controlled sequence

A sound sequence extracts documents, filters extraneous content, chunks with metadata, validates the batch, and writes it to the target table. Validation checks include non empty text, present metadata fields, and expected document counts. The write itself can use overwrite for a full rebuild of a defined table or append for incremental batches under controlled job semantics, and the choice should be stated with its reason. In Spark code on Databricks, a DataFrame write with format delta and a table name is the direct expression of the final step. Exam options often scramble this order, such as indexing before persisting or writing before filtering, and the scramble is the error to spot.

### Governance follows the data into the table

Once chunks live in Unity Catalog, catalog and schema privileges govern who can read them, and those privileges should mirror who may see the source documents. A chunk derived from a restricted manual inherits the sensitivity of that manual. Lineage from source tables through the chunk table to an index built from it lets owners trace why a passage can be retrieved. Treat the chunk table as a published dataset with an owner, a refresh schedule, and a retention rule, not as temporary scratch output. Stems mentioning leakage through a shared notebook copy are contrasting ungoverned persistence with exactly this governed table.

## How it works in practice

The example writes a small DataFrame of chunks to a Unity Catalog table using the Delta format. Keys are built before the write, so a later refresh can target whole documents.

```python
rows = [
    ("manual-42", 0, "heading path text", "manual-42.md", 3),
    ("manual-42", 1, "procedure step text", "manual-42.md", 4),
]
columns = ["doc_id", "chunk_seq", "text", "source_path", "page"]
chunks = spark.createDataFrame(rows, columns)
chunks.write.format("delta").mode("overwrite").saveAsTable(
    "main.rag.manual_chunks"
)
```

Read the sequence rather than the API. Rows carry doc_id and chunk_seq before any write happens, which is what makes a document level refresh possible later. The table name uses the catalog dot schema dot table form that Unity Catalog expects. In a real pipeline the overwrite shown here would be scoped by the job design, replacing the intended partition or document set under a controlled schedule rather than clobbering unrelated data. When you explain this lesson in a review, emphasise keys first, validation second, write mode third. That order is the assessed sequence in this objective. Keep ingestion idempotent in your head while you read any pipeline description. Ask what happens when the same document arrives twice, when a document is withdrawn, and when a correction replaces an earlier version. A pipeline that appends without a stable document key will eventually retrieve both the old and the new wording and present the contradiction to the model as if both were current. Stable keys, source metadata, and a deletion path are retrieval features, not housekeeping details. A preparation pipeline deserves the same scepticism as production code. Run a deliberately broken input through it, such as a document with a missing heading, a duplicated page, or text in an unexpected encoding, and watch whether the failure is loud or silent. Silent degradation is the dangerous outcome, because retrieval quality erodes while dashboards stay green. Loud failures with document identifiers attached let operators quarantine one source instead of debugging the whole corpus. Build those probes into ingestion checks from the start, and log per document outcomes so corpus health can be trended by source, owner, and format over time rather than discovered through user complaints. Refresh rehearsal belongs in the first production week for chunk tables. Take one source document, change a paragraph, run the refresh path, and verify through a query that retrieval now returns the new wording and not both versions side by side. Then withdraw a test document and confirm its chunks disappear from the table and from index results after sync. These two drills exercise keys, write scope, and deletion behaviour while the stakes are still synthetic. Teams that skip refresh rehearsal usually discover key design faults during a real correction, when both versions of a policy answer questions in parallel and nobody can say which copy the model saw last.

### Comparison

| Sequence step | Decision made there | Failure if skipped |
| --- | --- | --- |
| Extract and filter | Which documents and lines enter | Junk and stale text reach the table |
| Chunk with metadata | Boundaries plus doc keys and locations | Unkeyed chunks that cannot refresh safely |
| Validate the batch | Counts, fields, and empty text checks | Bad batches published to every consumer |
| Write to Unity Catalog | Mode chosen from key design | Divergent copies or duplicated chunks |

Write mode follows key design. Append without keys duplicates, and overwrite without scope destroys unrelated documents.

## Common pitfalls

- Keeping chunks only in notebook memory while teams build divergent private copies.
- Appending reruns without stable document and chunk keys, duplicating evidence.
- Writing before filtering, chunking, metadata, and validation steps complete.
- Ignoring Unity Catalog privileges for chunks derived from restricted sources.
- Treating overwrite as a harmless default without scoping what it replaces.

## Exam focus

- Persist chunks as a Delta Lake table governed in Unity Catalog.
- Design stable document and chunk keys before choosing a write mode.
- Order extraction, filtering, chunking, validation, and write correctly.
- Apply source sensitivity and lineage discipline to the chunk table.

## Summary

- Chunk tables in Unity Catalog replace divergent notebook copies.
- Stable keys make document refresh and withdrawal safe operations.
- Validation belongs before the write, not after consumers complain.
- Write mode is a consequence of key design and job scope.
- Chunks inherit the sensitivity of their source documents.
